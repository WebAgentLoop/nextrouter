package model

import (
	"math"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func createReserveTestUser(t *testing.T, quota int) User {
	t.Helper()
	user := User{
		Username:    "reserve-user-" + common.GetRandomString(6),
		Password:    "unused-password-hash",
		Role:        common.RoleCommonUser,
		Status:      common.UserStatusEnabled,
		Group:       "default",
		AuthVersion: 1,
		Quota:       decimal.NewFromInt(int64(quota)),
		AffCode:     "reserve-aff-" + common.GetRandomString(8),
	}
	require.NoError(t, DB.Create(&user).Error)
	return user
}

func createReserveTestToken(t *testing.T, remainQuota int) Token {
	t.Helper()
	token := Token{
		UserId:      1,
		Key:         "reserve-token-" + common.GetRandomString(8),
		Name:        "reserve-test",
		Status:      common.TokenStatusEnabled,
		ExpiredTime: -1,
		RemainQuota: decimal.NewFromInt(int64(remainQuota)),
	}
	require.NoError(t, token.Insert())
	return token
}

func getUserQuotaFromDB(t *testing.T, id int) decimal.Decimal {
	t.Helper()
	var user User
	require.NoError(t, DB.Select("quota").First(&user, id).Error)
	return user.Quota
}

func getTokenFromDB(t *testing.T, id int) Token {
	t.Helper()
	var token Token
	require.NoError(t, DB.First(&token, id).Error)
	return token
}

func resetBatchUpdateTestState(t *testing.T) {
	t.Helper()
	oldBatchEnabled := common.BatchUpdateEnabled
	common.BatchUpdateEnabled = false
	for i := range BatchUpdateTypeCount {
		batchUpdateLocks[i].Lock()
		batchUpdateStores[i] = make(map[int]int64)
		batchUpdateLocks[i].Unlock()
	}
	t.Cleanup(func() {
		common.BatchUpdateEnabled = oldBatchEnabled
		for i := range BatchUpdateTypeCount {
			batchUpdateLocks[i].Lock()
			batchUpdateStores[i] = make(map[int]int64)
			batchUpdateLocks[i].Unlock()
		}
	})
}

func TestTryReserveQuotaWithoutRedis(t *testing.T) {
	truncateTables(t)
	resetBatchUpdateTestState(t)

	user := createReserveTestUser(t, 100)
	reserved, err := TryReserveUserQuota(user.Id, decimal.NewFromInt(60))
	require.NoError(t, err)
	assert.True(t, reserved)
	assert.True(t, decimal.NewFromInt(40).Equal(getUserQuotaFromDB(t, user.Id)), "quota = %s", getUserQuotaFromDB(t, user.Id))

	reserved, err = TryReserveUserQuota(user.Id, decimal.NewFromInt(41))
	require.NoError(t, err)
	assert.False(t, reserved)
	assert.True(t, decimal.NewFromInt(40).Equal(getUserQuotaFromDB(t, user.Id)))

	token := createReserveTestToken(t, 80)
	reserved, err = TryReserveTokenQuota(token.Id, token.Key, decimal.NewFromInt(25), false)
	require.NoError(t, err)
	assert.True(t, reserved)
	reloaded := getTokenFromDB(t, token.Id)
	assert.True(t, decimal.NewFromInt(55).Equal(reloaded.RemainQuota), "remain = %s", reloaded.RemainQuota)
	assert.True(t, decimal.NewFromInt(25).Equal(reloaded.UsedQuota), "used = %s", reloaded.UsedQuota)

	reserved, err = TryReserveTokenQuota(token.Id, token.Key, decimal.NewFromInt(56), false)
	require.NoError(t, err)
	assert.False(t, reserved)
	assert.True(t, decimal.NewFromInt(55).Equal(getTokenFromDB(t, token.Id).RemainQuota))
}

func TestRedisBatchReserveNeverFallsBackToStaleDatabaseBalance(t *testing.T) {
	truncateTables(t)
	resetBatchUpdateTestState(t)
	useUserCacheMiniRedis(t)
	common.BatchUpdateEnabled = true

	user := createReserveTestUser(t, 10)
	reserved, err := TryReserveUserQuota(user.Id, decimal.NewFromInt(8))
	require.NoError(t, err)
	assert.True(t, reserved)
	assert.True(t, decimal.NewFromInt(10).Equal(getUserQuotaFromDB(t, user.Id)), "batch delta is not flushed yet")

	reserved, err = TryReserveUserQuota(user.Id, decimal.NewFromInt(3))
	require.NoError(t, err)
	assert.False(t, reserved, "stale DB balance must not authorize a second spend")
	cachedUser, err := GetUserCache(user.Id)
	require.NoError(t, err)
	assert.True(t, decimal.NewFromInt(2).Equal(cachedUser.Quota), "cached quota = %s", cachedUser.Quota)

	token := createReserveTestToken(t, 9)
	reserved, err = TryReserveTokenQuota(token.Id, token.Key, decimal.NewFromInt(7), false)
	require.NoError(t, err)
	assert.True(t, reserved)
	reserved, err = TryReserveTokenQuota(token.Id, token.Key, decimal.NewFromInt(3), false)
	require.NoError(t, err)
	assert.False(t, reserved)
	assert.True(t, decimal.NewFromInt(9).Equal(getTokenFromDB(t, token.Id).RemainQuota))

	batchUpdate()
	assert.True(t, decimal.NewFromInt(2).Equal(getUserQuotaFromDB(t, user.Id)), "quota = %s", getUserQuotaFromDB(t, user.Id))
	reloadedToken := getTokenFromDB(t, token.Id)
	assert.True(t, decimal.NewFromInt(2).Equal(reloadedToken.RemainQuota), "remain = %s", reloadedToken.RemainQuota)
	assert.True(t, decimal.NewFromInt(7).Equal(reloadedToken.UsedQuota), "used = %s", reloadedToken.UsedQuota)
}

func TestBatchUpdateAccumulatesTwoMaximumRequestCharges(t *testing.T) {
	truncateTables(t)
	resetBatchUpdateTestState(t)
	common.BatchUpdateEnabled = true

	// money-only: initial 200, two batch charges of 50 each, flush leaves 100.
	user := createReserveTestUser(t, 200)
	require.NoError(t, DecreaseUserQuota(user.Id, decimal.NewFromInt(50), false))
	require.NoError(t, DecreaseUserQuota(user.Id, decimal.NewFromInt(50), false))

	batchUpdate()
	assert.True(t, decimal.NewFromInt(100).Equal(getUserQuotaFromDB(t, user.Id)), "quota = %s", getUserQuotaFromDB(t, user.Id))
}

func TestBatchUpdateAccumulatorSaturatesOverflow(t *testing.T) {
	resetBatchUpdateTestState(t)

	addNewRecord(BatchUpdateTypeUserQuota, 1, math.MaxInt64)
	addNewRecord(BatchUpdateTypeUserQuota, 1, 1)
	batchUpdateLocks[BatchUpdateTypeUserQuota].Lock()
	assert.Equal(t, int64(math.MaxInt64), batchUpdateStores[BatchUpdateTypeUserQuota][1])
	batchUpdateLocks[BatchUpdateTypeUserQuota].Unlock()

	batchUpdateLocks[BatchUpdateTypeUserQuota].Lock()
	batchUpdateStores[BatchUpdateTypeUserQuota] = make(map[int]int64)
	batchUpdateLocks[BatchUpdateTypeUserQuota].Unlock()
	addNewRecord(BatchUpdateTypeUserQuota, 1, math.MinInt64)
	addNewRecord(BatchUpdateTypeUserQuota, 1, -1)
	batchUpdateLocks[BatchUpdateTypeUserQuota].Lock()
	assert.Equal(t, int64(math.MinInt64), batchUpdateStores[BatchUpdateTypeUserQuota][1])
	batchUpdateLocks[BatchUpdateTypeUserQuota].Unlock()
}

func TestReserveFallsBackToDatabaseWhenRedisIsUnavailable(t *testing.T) {
	truncateTables(t)
	resetBatchUpdateTestState(t)
	server := useUserCacheMiniRedis(t)

	user := createReserveTestUser(t, 20)
	require.NoError(t, populateUserCache(user))
	server.Close()

	// Redis 故障时降级为数据库条件更新：服务保持可用且不会超扣。
	reserved, err := TryReserveUserQuota(user.Id, decimal.NewFromInt(5))
	require.NoError(t, err)
	assert.True(t, reserved)
	assert.True(t, decimal.NewFromInt(15).Equal(getUserQuotaFromDB(t, user.Id)))

	reserved, err = TryReserveUserQuota(user.Id, decimal.NewFromInt(16))
	require.NoError(t, err)
	assert.False(t, reserved)
	assert.True(t, decimal.NewFromInt(15).Equal(getUserQuotaFromDB(t, user.Id)))
}

func TestSynchronousReserveCompensatesCacheWhenPersistenceFails(t *testing.T) {
	truncateTables(t)
	resetBatchUpdateTestState(t)
	useUserCacheMiniRedis(t)

	user := createReserveTestUser(t, 10)
	require.NoError(t, populateUserCache(user))
	require.NoError(t, DB.Delete(&user).Error)

	reserved, err := TryReserveUserQuota(user.Id, decimal.NewFromInt(6))
	assert.False(t, reserved)
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
	cached, cacheErr := cacheGetUserBase(user.Id)
	require.NoError(t, cacheErr)
	assert.True(t, decimal.NewFromInt(10).Equal(cached.Quota), "quota = %s", cached.Quota)

	token := createReserveTestToken(t, 12)
	_, err = GetTokenByKey(token.Key, true)
	require.NoError(t, err)
	require.NoError(t, DB.Delete(&token).Error)
	reserved, err = TryReserveTokenQuota(token.Id, token.Key, decimal.NewFromInt(7), false)
	assert.False(t, reserved)
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
	cachedToken, cacheErr := cacheGetTokenByKey(token.Key)
	require.NoError(t, cacheErr)
	assert.True(t, decimal.NewFromInt(12).Equal(cachedToken.RemainQuota), "remain = %s", cachedToken.RemainQuota)
	assert.True(t, cachedToken.UsedQuota.IsZero(), "used = %s", cachedToken.UsedQuota)
}

func TestTokenCacheInitPreservesLiveQuotaAndFenceBlocksStaleSnapshot(t *testing.T) {
	truncateTables(t)
	resetBatchUpdateTestState(t)
	server := useUserCacheMiniRedis(t)

	token := createReserveTestToken(t, 100)
	loaded, err := GetTokenByKey(token.Key, true)
	require.NoError(t, err)
	stale := *loaded

	result, err := cacheApplyTokenQuotaDelta(token.Id, token.Key, common.MoneyToMinor(decimal.NewFromInt(70).Neg()))
	require.NoError(t, err)
	require.Equal(t, cacheQuotaOK, result)

	// 已存在的哈希只刷新 TTL：数据库快照不得覆盖已被原子预扣的余额。
	code, err := cacheInitToken(stale)
	require.NoError(t, err)
	assert.Equal(t, 2, code)
	cached, err := cacheGetTokenByKey(token.Key)
	require.NoError(t, err)
	assert.True(t, decimal.NewFromInt(30).Equal(cached.RemainQuota), "remain = %s", cached.RemainQuota)

	// 变更期间：fence 删除缓存并拦截并发读者手中的过期快照。
	require.NoError(t, invalidateTokenCacheForMutation(token.Key))
	code, err = cacheInitToken(stale)
	require.NoError(t, err)
	assert.Zero(t, code, "the pre-mutation snapshot must not be published while fenced")
	_, err = cacheGetTokenByKey(token.Key)
	assert.Error(t, err)

	// fence 过期后可重新从数据库水合。
	server.FastForward(time.Duration(tokenCacheFenceSeconds+1) * time.Second)
	fresh, err := GetTokenByKey(token.Key, false)
	require.NoError(t, err)
	assert.True(t, decimal.NewFromInt(100).Equal(fresh.RemainQuota), "remain = %s", fresh.RemainQuota)
	cached, err = cacheGetTokenByKey(token.Key)
	require.NoError(t, err)
	assert.True(t, decimal.NewFromInt(100).Equal(cached.RemainQuota), "remain = %s", cached.RemainQuota)
}
