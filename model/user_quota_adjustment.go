package model

import (
	"errors"

	"github.com/QuantumNous/new-api/common"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

var (
	ErrInvalidUserQuotaAdjustment = errors.New("invalid user quota adjustment")
	ErrUserQuotaPermission        = errors.New("cannot adjust quota for this user role")
)

// UserQuotaAdjustment is the immutable database snapshot of a committed manual
// adjustment. Pending relay deductions in the quota cache are not part of it.
type UserQuotaAdjustment struct {
	UserID   int
	Username string
	Before   decimal.Decimal
	After    decimal.Decimal
}

func AdjustUserQuota(userID, operatorRole int, mode string, value decimal.Decimal) (*UserQuotaAdjustment, error) {
	if userID <= 0 || (mode != "add" && mode != "subtract" && mode != "override") {
		return nil, ErrInvalidUserQuotaAdjustment
	}
	if mode != "override" && value.LessThanOrEqual(decimal.Zero) {
		return nil, ErrInvalidUserQuotaAdjustment
	}
	if err := common.ValidateMoney(value); err != nil {
		return nil, ErrWalletQuotaLimitExceeded
	}

	var adjustment UserQuotaAdjustment
	err := DB.Transaction(func(tx *gorm.DB) error {
		var user User
		if err := lockForUpdate(tx).First(&user, userID).Error; err != nil {
			return err
		}
		if operatorRole != common.RoleRootUser && operatorRole <= user.Role {
			return ErrUserQuotaPermission
		}
		if err := common.ValidateMoney(user.Quota); err != nil {
			return ErrWalletQuotaLimitExceeded
		}
		quota := value
		switch mode {
		case "add":
			quota = user.Quota.Add(value)
		case "subtract":
			quota = user.Quota.Sub(value)
		}
		after, err := common.MoneyFromDecimalStrict(quota)
		if err != nil {
			return ErrWalletQuotaLimitExceeded
		}
		// An unchanged override is a successful operation, including on MySQL
		// configurations that count only changed rows in RowsAffected.
		if !after.Equal(user.Quota) {
			result := tx.Model(&User{}).Where("id = ?", userID).Update("quota", after.String())
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected != 1 {
				return gorm.ErrRecordNotFound
			}
		}
		adjustment = UserQuotaAdjustment{UserID: user.Id, Username: user.Username, Before: user.Quota, After: after}
		return nil
	})
	if err != nil {
		return nil, err
	}

	// Apply only the committed difference, preserving outstanding reservations.
	delta := adjustment.After.Sub(adjustment.Before)
	if !delta.IsZero() {
		if err := cacheIncrUserQuota(userID, common.MoneyToMinor(delta)); err != nil {
			common.SysError(common.LogText("failed to sync manual quota adjustment for user %d: %s", userID, err))
		}
	}
	return &adjustment, nil
}
