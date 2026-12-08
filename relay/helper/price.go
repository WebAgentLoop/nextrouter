package helper

import (
	"errors"
	"fmt"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/i18n"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/pkg/billingexpr"
	"github.com/QuantumNous/new-api/pkg/jsplugin"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/relaykit/relayconvert/reasoning"
	"github.com/QuantumNous/new-api/relaykit/types"
	"github.com/QuantumNous/new-api/setting/billing_setting"
	"github.com/QuantumNous/new-api/setting/model_setting"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
	hostreasoning "github.com/QuantumNous/new-api/setting/reasoning"
	hosttypes "github.com/QuantumNous/new-api/types"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

func modelPriceNotConfiguredError(c *gin.Context, modelName string, userId int) error {
	key := i18n.MsgRelayModelPriceNotConfigured
	if model.IsAdmin(userId) {
		key = i18n.MsgRelayModelPriceNotConfiguredAdmin
	}
	return errors.New(i18n.T(c, key, map[string]any{"Model": modelName}))
}

// HandleGroupRatio checks for "auto_group" in the context and updates the group ratio and relayInfo.UsingGroup if present
func HandleGroupRatio(ctx *gin.Context, relayInfo *relaycommon.RelayInfo) hosttypes.GroupRatioInfo {
	groupRatioInfo := hosttypes.GroupRatioInfo{
		GroupRatio:        1.0, // default ratio
		GroupSpecialRatio: -1,
	}

	// check auto group
	autoGroup, exists := ctx.Get("auto_group")
	if exists {
		logger.LogDebug(ctx, "final group: %s", autoGroup)
		relayInfo.UsingGroup = autoGroup.(string)
	}

	// check user group special ratio
	userGroupRatio, ok := ratio_setting.GetGroupGroupRatio(relayInfo.UserGroup, relayInfo.UsingGroup)
	if ok {
		// user group special ratio
		groupRatioInfo.GroupSpecialRatio = userGroupRatio
		groupRatioInfo.GroupRatio = userGroupRatio
		groupRatioInfo.HasSpecialRatio = true
	} else {
		// normal group ratio
		groupRatioInfo.GroupRatio = ratio_setting.GetGroupRatio(relayInfo.UsingGroup)
	}

	return groupRatioInfo
}

// noteMoneyClamp records the first money saturation event onto relayInfo so it
// can later be attached to the consume log's admin_info for auditing. First
// non-nil wins.
func noteMoneyClamp(info *relaycommon.RelayInfo, clamp *common.MoneyClamp) {
	if clamp == nil || info == nil {
		return
	}
	if info.MoneyClamp == nil {
		info.MoneyClamp = clamp
	}
}

func ModelPriceHelper(c *gin.Context, info *relaycommon.RelayInfo, promptTokens int, meta *types.TokenCountMeta) (hosttypes.PriceData, error) {
	if info != nil {
		if matched := resolveBillingModelName(info.GetOriginModelName()); matched != "" && matched != info.OriginModelName {
			info.BillingModelName = matched
		}
	}
	billingModelName := info.GetBillingModelName()
	modelPrice, usePrice := ratio_setting.GetModelPrice(billingModelName, false)

	groupRatioInfo := HandleGroupRatio(c, info)

	// Single-track: BillingRate converts the USD base price to the base
	// currency; group ratios stay pure discount coefficients. Money only.
	rate := operation_setting.GetBillingRate()
	var moneyToPreConsume decimal.Decimal

	// Check if this model uses tiered_expr billing
	if billing_setting.GetBillingMode(billingModelName) == billing_setting.BillingModeTieredExpr {
		return modelPriceHelperTiered(c, info, billingModelName, promptTokens, groupRatioInfo)
	}

	var modelRatio float64
	var completionRatio float64
	var cacheRatio float64
	var imageRatio float64
	var cacheCreationRatio float64
	var cacheCreationRatio5m float64
	var cacheCreationRatio1h float64
	var cacheCreationRatio12h float64
	var audioRatio float64
	var audioCompletionRatio float64
	var freeModel bool
	if !usePrice {
		preConsumeMultiplier, err := operation_setting.InputPreConsumeMultiplier()
		if err != nil {
			return hosttypes.PriceData{}, err
		}
		preConsumedTokens := float64(promptTokens) * preConsumeMultiplier
		var success bool
		var matchName string
		modelRatio, success, matchName = ratio_setting.GetModelRatio(billingModelName)
		if !success {
			acceptUnsetRatio := false
			if info.UserSetting.AcceptUnsetRatioModel {
				acceptUnsetRatio = true
			}
			if !acceptUnsetRatio {
				return hosttypes.PriceData{}, modelPriceNotConfiguredError(c, matchName, info.UserId)
			}
		}
		completionRatio = ratio_setting.GetCompletionRatio(billingModelName)
		cacheRatio, _ = ratio_setting.GetCacheRatio(billingModelName)
		cacheCreationRatio, _ = ratio_setting.GetCreateCacheRatio(billingModelName)
		cacheCreationRatio5m = cacheCreationRatio
		// 固定1h和5min缓存写入价格的比例
		cacheCreationRatio1h = cacheCreationRatio * hosttypes.ClaudeCacheCreation1hMultiplier
		cacheCreationRatio12h = cacheCreationRatio * hosttypes.OpenAICacheCreation12hMultiplier
		imageRatio, _ = ratio_setting.GetImageRatio(billingModelName)
		audioRatio = ratio_setting.GetAudioRatio(billingModelName)
		audioCompletionRatio = ratio_setting.GetAudioCompletionRatio(billingModelName)
		// Single-track: money = weightedTokens * ratio * BillingRate * 2 / 1M (8dp).
		moneyRaw := decimal.NewFromFloat(preConsumedTokens).Mul(decimal.NewFromFloat(modelRatio)).Mul(decimal.NewFromFloat(groupRatioInfo.GroupRatio)).Mul(decimal.NewFromFloat(rate)).Mul(decimal.NewFromInt(2)).Div(decimal.NewFromInt(1_000_000))
		var moneyClamp *common.MoneyClamp
		moneyToPreConsume, moneyClamp = common.MoneyFromDecimalChecked(moneyRaw)
		noteMoneyClamp(info, moneyClamp)
		if moneyClamp != nil {
			return hosttypes.PriceData{}, moneyClamp
		}
		if _, image := info.Request.(*dto.ImageRequest); image {
			// Frozen base-money estimate before request ratios.
			beforeRaw := decimal.NewFromFloat(preConsumedTokens).Mul(decimal.NewFromFloat(modelRatio)).Mul(decimal.NewFromFloat(rate)).Mul(decimal.NewFromInt(2)).Div(decimal.NewFromInt(1_000_000))
			beforeMoney, beforeClamp := common.MoneyFromDecimalChecked(beforeRaw)
			noteMoneyClamp(info, beforeClamp)
			if beforeClamp != nil {
				return hosttypes.PriceData{}, beforeClamp
			}
			info.ImageMoneyBeforeGroup = beforeMoney
		}
	} else {
		if meta.ImagePriceRatio != 0 {
			modelPrice = modelPrice * meta.ImagePriceRatio
		}
		if _, image := info.Request.(*dto.ImageRequest); image {
			// Single-track: per-image money before group ratio.
			moneyPerImage, moneyClamp := common.MoneyFromDecimalChecked(decimal.NewFromFloat(modelPrice).Mul(decimal.NewFromFloat(rate)))
			noteMoneyClamp(info, moneyClamp)
			if moneyClamp != nil {
				return hosttypes.PriceData{}, moneyClamp
			}
			info.ImageMoneyBeforeGroup = moneyPerImage
		}
	}

	// check if free model pre-consume is disabled
	if !operation_setting.GetQuotaSetting().EnableFreeModelPreConsume {
		// if model price or ratio is 0, do not pre-consume money
		if groupRatioInfo.GroupRatio == 0 {
			moneyToPreConsume = decimal.Zero
			freeModel = true
		} else if usePrice {
			if modelPrice == 0 {
				moneyToPreConsume = decimal.Zero
				freeModel = true
			}
		} else {
			if modelRatio == 0 {
				moneyToPreConsume = decimal.Zero
				freeModel = true
			}
		}
	}

	priceData := hosttypes.PriceData{
		FreeModel:             freeModel,
		ModelPrice:            modelPrice,
		ModelRatio:            modelRatio,
		CompletionRatio:       completionRatio,
		GroupRatioInfo:        groupRatioInfo,
		UsePrice:              usePrice,
		CacheRatio:            cacheRatio,
		ImageRatio:            imageRatio,
		AudioRatio:            audioRatio,
		AudioCompletionRatio:  audioCompletionRatio,
		CacheCreationRatio:    cacheCreationRatio,
		CacheCreation5mRatio:  cacheCreationRatio5m,
		CacheCreation1hRatio:  cacheCreationRatio1h,
		CacheCreation12hRatio: cacheCreationRatio12h,
		MoneyToPreConsume:     moneyToPreConsume,
		BillingRate:           rate,
	}
	if usePrice {
		for name, ratio := range meta.BillingRatios {
			priceData.AddOtherRatio(name, ratio)
		}
	}
	if request, image := info.Request.(*dto.ImageRequest); image {
		count, err := request.ImageCount(false)
		if err != nil {
			return hosttypes.PriceData{}, err
		}
		if usePrice {
			priceData.AddOtherRatio("n", float64(count))
		}
		if !usePrice {
			// Single-track: money before group * group ratio, then other ratios.
			imageMoney, moneyClamp := common.MoneyFromDecimalChecked(info.ImageMoneyBeforeGroup.Mul(decimal.NewFromFloat(groupRatioInfo.GroupRatio)))
			noteMoneyClamp(info, moneyClamp)
			if moneyClamp != nil {
				return hosttypes.PriceData{}, moneyClamp
			}
			imageMoney = priceData.ApplyOtherRatiosToDecimal(imageMoney)
			imageMoneyStored, moneyClamp := common.MoneyFromDecimalChecked(imageMoney)
			noteMoneyClamp(info, moneyClamp)
			if moneyClamp != nil {
				return hosttypes.PriceData{}, moneyClamp
			}
			priceData.MoneyToPreConsume = imageMoneyStored
			moneyToPreConsume = imageMoneyStored
		}
	}
	if usePrice {
		// Single-track: money = USD * BillingRate * GroupRatio, then other ratios.
		usdTotal := decimal.NewFromFloat(modelPrice).Mul(decimal.NewFromFloat(rate)).Mul(decimal.NewFromFloat(groupRatioInfo.GroupRatio))
		moneyTotal := priceData.ApplyOtherRatiosToDecimal(usdTotal)
		moneyStored, moneyClamp := common.MoneyFromDecimalChecked(moneyTotal)
		noteMoneyClamp(info, moneyClamp)
		if moneyClamp != nil {
			return hosttypes.PriceData{}, moneyClamp
		}
		priceData.MoneyToPreConsume = moneyStored
		moneyToPreConsume = moneyStored
	}

	if common.DebugEnabled {
		logger.LogDebug(c, "model_price_helper result: %s", priceData.ToSetting())
	}
	info.PriceData = priceData
	info.BillingRate = rate
	info.MoneyPreConsume = moneyToPreConsume
	return priceData, nil
}

// ModelPriceHelperPerCall 按次/按量计费的 PriceHelper (MJ、Task)
func ModelPriceHelperPerCall(c *gin.Context, info *relaycommon.RelayInfo) (hosttypes.PriceData, error) {
	groupRatioInfo := HandleGroupRatio(c, info)

	modelPrice, success := ratio_setting.GetModelPrice(info.OriginModelName, true)
	usePrice := success
	var modelRatio float64

	if !success {
		defaultPrice, ok := ratio_setting.GetDefaultModelPriceMap()[info.OriginModelName]
		if ok {
			modelPrice = defaultPrice
			usePrice = true
		} else {
			var ratioSuccess bool
			var matchName string
			modelRatio, ratioSuccess, matchName = ratio_setting.GetModelRatio(info.OriginModelName)
			acceptUnsetRatio := false
			if info.UserSetting.AcceptUnsetRatioModel {
				acceptUnsetRatio = true
			}
			if !ratioSuccess && !acceptUnsetRatio {
				return hosttypes.PriceData{}, modelPriceNotConfiguredError(c, matchName, info.UserId)
			}
		}
	}

	var moneyAmount decimal.Decimal
	freeModel := false
	// Single-track: money = USD * BillingRate * GroupRatio (8dp).
	rate := operation_setting.GetBillingRate()

	if usePrice {
		money, moneyClamp := common.MoneyFromDecimalChecked(decimal.NewFromFloat(modelPrice).Mul(decimal.NewFromFloat(rate)).Mul(decimal.NewFromFloat(groupRatioInfo.GroupRatio)))
		noteMoneyClamp(info, moneyClamp)
		if moneyClamp != nil {
			return hosttypes.PriceData{}, moneyClamp
		}
		moneyAmount = money
		if !operation_setting.GetQuotaSetting().EnableFreeModelPreConsume {
			if groupRatioInfo.GroupRatio == 0 || modelPrice == 0 {
				moneyAmount = decimal.Zero
				freeModel = true
			}
		}
	} else {
		// 按量计费：以模型倍率的一半作为预扣金额（美元单价）
		usdPerCall := decimal.NewFromFloat(modelRatio).Div(decimal.NewFromInt(2))
		money, moneyClamp := common.MoneyFromDecimalChecked(usdPerCall.Mul(decimal.NewFromFloat(rate)).Mul(decimal.NewFromFloat(groupRatioInfo.GroupRatio)))
		noteMoneyClamp(info, moneyClamp)
		if moneyClamp != nil {
			return hosttypes.PriceData{}, moneyClamp
		}
		moneyAmount = money
		modelPrice = -1
		if !operation_setting.GetQuotaSetting().EnableFreeModelPreConsume {
			if groupRatioInfo.GroupRatio == 0 || modelRatio == 0 {
				moneyAmount = decimal.Zero
				freeModel = true
			}
		}
	}

	priceData := hosttypes.PriceData{
		FreeModel:      freeModel,
		ModelPrice:     modelPrice,
		ModelRatio:     modelRatio,
		UsePrice:       usePrice,
		MoneyAmount:    moneyAmount,
		BillingRate:    rate,
		GroupRatioInfo: groupRatioInfo,
	}
	info.BillingRate = rate
	info.MoneyPreConsume = moneyAmount
	return priceData, nil
}

func HasModelBillingConfig(modelName string) bool {
	if _, ok := ratio_setting.GetModelPrice(modelName, false); ok {
		return true
	}
	if _, ok, _ := ratio_setting.GetModelRatio(modelName); ok {
		return true
	}
	if billing_setting.GetBillingMode(modelName) != billing_setting.BillingModeTieredExpr {
		return false
	}
	expr, ok := billing_setting.GetBillingExpr(modelName)
	return ok && strings.TrimSpace(expr) != ""
}

// HasPriceOrRatioEntry reports whether name has a configured price, ratio, or
// tiered billing-mode entry after a single wildcard normalization. Self-use
// fallback does not count as a configured ratio.
func HasPriceOrRatioEntry(name string) bool {
	formatted := ratio_setting.FormatMatchingModelName(name)
	if _, ok := ratio_setting.GetModelPrice(formatted, false); ok {
		return true
	}
	if ratio_setting.HasConfiguredModelRatio(formatted) {
		return true
	}
	return billing_setting.GetBillingMode(formatted) == billing_setting.BillingModeTieredExpr
}

func resolveBillingModelName(origin string) string {
	var candidates []string
	if !reasoning.ParseModelModifiers(origin).HasModifiers() {
		candidates = append(candidates, origin)
	}
	candidates = append(candidates, hostreasoning.CanonicalBillingModelNames(origin)...)
	base := hostreasoning.BaseModelName(origin)
	// DeepSeek thinking tails (-none/-low/-max) bill at the base model's price,
	// with or without @ modifiers after them.
	if deepSeekBase, _, _, ok := reasoning.ParseDeepSeekV4ThinkingSuffix(base); ok && !model_setting.ShouldPreserveThinkingSuffix(base) {
		candidates = append(candidates, deepSeekBase)
	}
	candidates = append(candidates, base)

	seen := make(map[string]struct{}, len(candidates))
	matched := ""
	for _, name := range candidates {
		if name == "" {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		seen[name] = struct{}{}
		if HasPriceOrRatioEntry(name) {
			matched = name
			break
		}
	}
	if matched == "" {
		matched = base
	}
	return matched
}

func modelPriceHelperTiered(c *gin.Context, info *relaycommon.RelayInfo, billingModelName string, promptTokens int, groupRatioInfo hosttypes.GroupRatioInfo) (hosttypes.PriceData, error) {
	exprStr, ok := billing_setting.GetBillingExpr(billingModelName)
	if !ok {
		return hosttypes.PriceData{}, fmt.Errorf("model %s is configured as tiered_expr but has no billing expression", billingModelName)
	}
	exprHash := billingexpr.ExprHashString(exprStr)
	usedVars := billingexpr.UsedVarsByHash(exprStr, exprHash)
	if usedVars["u"] {
		return hosttypes.PriceData{}, errors.New(i18n.T(c, i18n.MsgRelayTaskUsagePriceUnsupported, map[string]any{"Model": billingModelName}))
	}
	fixedPricing := billingexpr.UsesFixedPricingByHash(exprStr, exprHash)
	value, _ := c.Get(jsplugin.ContextKeyRelayEndpoint)
	if endpoint, ok := value.(jsplugin.PinnedEndpoint); ok && !fixedPricing {
		for _, candidate := range endpoint.Candidates {
			pluginKey := candidate.Plugin.Meta.Key
			if _, overridden := billing_setting.GetPluginBillingExpr(pluginKey, endpoint.Model); overridden {
				continue
			}
			if _, overridden := billing_setting.GetPluginBillingExpr(pluginKey, endpoint.MappedModel); endpoint.MappedModel != "" && overridden {
				continue
			}
			taskBillingModel := endpoint.Model
			if billing_setting.GetBillingMode(taskBillingModel) != billing_setting.BillingModeTieredExpr {
				taskBillingModel = endpoint.MappedModel
			}
			// Task expressions return USD; ordinary expressions return USD *
			// 1M. Even a constant without u() cannot safely serve both contracts.
			if taskBillingModel == billingModelName {
				return hosttypes.PriceData{}, errors.New(i18n.T(c, i18n.MsgRelaySharedTaskPriceNeedsOverride, map[string]any{"Model": billingModelName, "Plugin": pluginKey}))
			}
		}
	}
	if info.RelayFormat == types.RelayFormatOpenAIRealtime && fixedPricing {
		return hosttypes.PriceData{}, fmt.Errorf("fixed pricing is not supported for Realtime requests")
	}

	preConsumeMultiplier, err := operation_setting.InputPreConsumeMultiplier()
	if err != nil {
		return hosttypes.PriceData{}, err
	}

	requestInput, err := ResolveIncomingBillingExprRequestInput(c, info, usedVars["param"])
	if err != nil {
		return hosttypes.PriceData{}, err
	}
	if usedVars["image_count"] {
		requestInput, err = ResolveImageBillingRequestInput(c, info, requestInput)
		if err != nil {
			return hosttypes.PriceData{}, err
		}
	}

	rawCost, trace, err := billingexpr.RunExprByHashWithRequest(exprStr, exprHash, billingexpr.TokenParams{
		P:   float64(promptTokens),
		C:   0,
		Len: float64(promptTokens),
	}, requestInput)
	if err != nil {
		return hosttypes.PriceData{}, fmt.Errorf("model %s tiered expr run failed: %w", billingModelName, err)
	}

	// Single-track: money = USD * BillingRate * GroupRatio (USD = rawCost
	// per $/1M coefficients), 8dp saturation.
	rate := operation_setting.GetBillingRate()
	usd := rawCost / 1_000_000
	moneyReserved, moneyClamp := common.MoneyFromDecimalChecked(decimal.NewFromFloat(usd).Mul(decimal.NewFromFloat(rate)))
	noteMoneyClamp(info, moneyClamp)
	if moneyClamp != nil {
		return hosttypes.PriceData{}, moneyClamp
	}
	// Scale the reservation, preserving the expression's context-length tier
	// and leaving actual settlement and fixed request prices unchanged.
	if trace.BillingUnit != billingexpr.BillingUnitRequest {
		moneyReserved, moneyClamp = common.MoneyFromDecimalChecked(moneyReserved.Mul(decimal.NewFromFloat(preConsumeMultiplier)))
		noteMoneyClamp(info, moneyClamp)
		if moneyClamp != nil {
			return hosttypes.PriceData{}, moneyClamp
		}
	}
	moneyAfter, moneyClamp := common.MoneyFromDecimalChecked(moneyReserved.Mul(decimal.NewFromFloat(groupRatioInfo.GroupRatio)))
	noteMoneyClamp(info, moneyClamp)
	if moneyClamp != nil {
		return hosttypes.PriceData{}, moneyClamp
	}
	preConsumedMoney := moneyAfter

	freeModel := false
	if !operation_setting.GetQuotaSetting().EnableFreeModelPreConsume {
		if groupRatioInfo.GroupRatio == 0 {
			preConsumedMoney = decimal.Zero
			moneyAfter = decimal.Zero
			freeModel = true
		}
	}

	snapshot := &billingexpr.BillingSnapshot{
		EstimatedImageCount:       trace.ImageCount,
		BillingMode:               billing_setting.BillingModeTieredExpr,
		ModelName:                 billingModelName,
		ExprString:                exprStr,
		ExprHash:                  exprHash,
		GroupRatio:                groupRatioInfo.GroupRatio,
		EstimatedPromptTokens:     promptTokens,
		EstimatedCompletionTokens: 0,
		PreConsumeMultiplier:      preConsumeMultiplier,
		EstimatedTier:             trace.MatchedTier,
		EstimatedBillingUnit:      trace.BillingUnit,
		EstimatedFixedPrice:       trace.FixedPrice,
		ExprVersion:               billingexpr.ExprVersion(exprStr),
		BillingRate:               rate,
		EstimatedMoneyBeforeGroup: moneyReserved,
		EstimatedMoneyAfterGroup:  moneyAfter,
	}
	info.TieredBillingSnapshot = snapshot
	info.BillingRequestInput = &requestInput

	priceData := hosttypes.PriceData{
		FreeModel:         freeModel,
		GroupRatioInfo:    groupRatioInfo,
		MoneyToPreConsume: moneyAfter,
		BillingRate:       rate,
	}

	logger.LogDebug(c, "model_price_helper_tiered result: model=%s preConsume=%s groupRatio=%.2f tier=%s", billingModelName, preConsumedMoney.StringFixed(8), groupRatioInfo.GroupRatio, trace.MatchedTier)

	info.PriceData = priceData
	info.BillingRate = rate
	info.MoneyPreConsume = moneyAfter
	return priceData, nil
}
