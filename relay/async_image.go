package relay

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/pkg/billingexpr"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	relayconstant "github.com/QuantumNous/new-api/relay/constant"
	"github.com/QuantumNous/new-api/relay/helper"
	"github.com/QuantumNous/new-api/relay/requestplugin"
	"github.com/QuantumNous/new-api/relaykit/dto"
	relaytypes "github.com/QuantumNous/new-api/relaykit/types"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting/model_setting"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/QuantumNous/new-api/types"
	"github.com/bytedance/gopkg/util/gopool"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

const (
	asyncImageDefaultConcurrency = 10
	asyncImageMaxConcurrency     = 128
	asyncImageLeaseDuration      = 60 * time.Second
	asyncImagePollInterval       = 2 * time.Second
	asyncImageCleanupInterval    = 15 * time.Minute
	asyncImageCleanupBatch       = 500
)

var asyncImageWakeup = make(chan struct{}, 1)

func NotifyAsyncImageWorker() {
	select {
	case asyncImageWakeup <- struct{}{}:
	default:
	}
}

func AsyncImageGenerationEnabled() bool {
	value := strings.TrimSpace(os.Getenv("ASYNC_IMAGE_GENERATION_ENABLED"))
	if value == "" {
		return true
	}
	enabled, err := strconv.ParseBool(value)
	return err == nil && enabled
}

func AsyncImageMaxPendingPerUser() int {
	return operation_setting.GetAsyncImageSetting().MaxPendingPerUser
}

func StartAsyncImageWorkers() {
	if !AsyncImageGenerationEnabled() {
		return
	}
	concurrency := asyncImageWorkerConcurrency()
	for i := 0; i < concurrency; i++ {
		runnerID := fmt.Sprintf("%s-image-%d-%s", common.NodeName, i, common.GetRandomString(8))
		go runAsyncImageWorker(runnerID)
	}
	go runAsyncImageCleanup()
}

func asyncImageWorkerConcurrency() int {
	raw := strings.TrimSpace(os.Getenv("ASYNC_IMAGE_WORKER_CONCURRENCY"))
	if raw == "" {
		return asyncImageDefaultConcurrency
	}
	concurrency, err := strconv.Atoi(raw)
	if err != nil || concurrency < 1 || concurrency > asyncImageMaxConcurrency {
		logger.LogWarn(context.Background(), fmt.Sprintf(
			"ASYNC_IMAGE_WORKER_CONCURRENCY must be between 1 and %d; using default %d",
			asyncImageMaxConcurrency, asyncImageDefaultConcurrency,
		))
		return asyncImageDefaultConcurrency
	}
	return concurrency
}

func runAsyncImageWorker(runnerID string) {
	ticker := time.NewTicker(asyncImagePollInterval)
	defer ticker.Stop()
	for {
		runAsyncImageWorkerPass(runnerID)
		select {
		case <-ticker.C:
		case <-asyncImageWakeup:
		}
	}
}

func runAsyncImageWorkerPass(runnerID string) {
	now := time.Now().Unix()
	tasks, err := model.ClaimAsyncImageTasks(runnerID, now, now+int64(asyncImageLeaseDuration.Seconds()), 1)
	if err != nil {
		logger.LogWarn(context.Background(), fmt.Sprintf("claim async image task failed: %v", err))
		return
	}
	for _, task := range tasks {
		executeAsyncImageTask(runnerID, task)
	}
}

func executeAsyncImageTask(runnerID string, task *model.Task) {
	ctx, cancel := context.WithTimeout(context.Background(), asyncImageUpstreamTimeout())
	defer cancel()

	heartbeatDone := make(chan struct{})
	go func() {
		ticker := time.NewTicker(asyncImageLeaseDuration / 3)
		defer ticker.Stop()
		for {
			select {
			case <-heartbeatDone:
				return
			case <-ticker.C:
				if !model.RenewAsyncImageTaskLease(task.TaskID, runnerID, time.Now().Add(asyncImageLeaseDuration).Unix()) {
					cancel()
					return
				}
			}
		}
	}()
	defer close(heartbeatDone)
	if task.BillingStatus == "settling" && len(task.AsyncImageResult) > 0 {
		completedAt := time.Now().Unix()
		won, err := model.FinishAsyncImageTask(task.TaskID, runnerID, model.TaskStatusSuccess,
			task.AsyncImageResult, "", completedAt, completedAt+int64(asyncImageRetentionDuration().Seconds()))
		if err != nil || !won {
			logger.LogWarn(ctx, fmt.Sprintf("recover async image settlement task=%s won=%t err=%v", task.TaskID, won, err))
		}
		return
	}

	fail := func(err error) {
		reason := common.LocalLogPreview(err.Error())
		service.RefundTaskQuota(ctx, task, reason)
		now := time.Now().Unix()
		won, updateErr := model.FinishAsyncImageTask(task.TaskID, runnerID, model.TaskStatusFailure, nil, reason, now, now+int64(asyncImageRetentionDuration().Seconds()))
		if updateErr != nil || !won {
			logger.LogWarn(ctx, fmt.Sprintf("finish async image failure task=%s won=%t err=%v", task.TaskID, won, updateErr))
		}
	}

	var imageRequest dto.ImageRequest
	if err := common.Unmarshal(task.PrivateData.AsyncImageRequest, &imageRequest); err != nil {
		fail(fmt.Errorf("decode async image request: %w", err))
		return
	}
	var initialChannel *model.Channel
	channel, err := model.GetChannelById(task.ChannelId, true)
	if err == nil && channel != nil && channel.Status == common.ChannelStatusEnabled {
		initialChannel = channel
	}
	token, err := model.GetTokenById(task.PrivateData.TokenId)
	if err != nil {
		fail(fmt.Errorf("load token: %w", err))
		return
	}
	user, err := model.GetUserById(task.UserId, false)
	if err != nil {
		fail(fmt.Errorf("load user: %w", err))
		return
	}

	recorder := httptest.NewRecorder()
	c := gin.CreateTestContextOnly(recorder, gin.New())
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, "/v1/images/generations", bytes.NewReader(task.PrivateData.AsyncImageRequest))
	if err != nil {
		fail(err)
		return
	}
	request.Header.Set("Content-Type", "application/json")
	c.Request = request
	c.Set(common.RequestIdKey, common.NewRequestId())
	c.Set("id", task.UserId)
	c.Set("token_id", token.Id)
	c.Set("token_key", token.Key)
	c.Set("token_name", task.PrivateData.TokenName)
	c.Set("token_unlimited_quota", token.UnlimitedQuota)
	c.Set("token_quota", token.RemainQuota)
	c.Set("group", task.Group)
	c.Set("original_model", task.Properties.OriginModelName)
	common.SetContextKey(c, constant.ContextKeyUserId, task.UserId)
	common.SetContextKey(c, constant.ContextKeyUserGroup, user.Group)
	common.SetContextKey(c, constant.ContextKeyUserQuota, user.Quota)
	common.SetContextKey(c, constant.ContextKeyUserEmail, user.Email)
	common.SetContextKey(c, constant.ContextKeyUserSetting, user.GetSetting())
	common.SetContextKey(c, constant.ContextKeyUsingGroup, task.Group)
	tokenGroup := token.Group
	if tokenGroup == "" {
		tokenGroup = user.Group
	}
	common.SetContextKey(c, constant.ContextKeyTokenGroup, tokenGroup)
	common.SetContextKey(c, constant.ContextKeyTokenCrossGroupRetry, token.CrossGroupRetry)
	common.SetContextKey(c, constant.ContextKeyRequestStartTime, time.Now())
	if tokenGroup == "auto" {
		common.SetContextKey(c, constant.ContextKeyAutoGroup, task.Group)
		for index, group := range service.GetUserAutoGroup(user.Group) {
			if group == task.Group {
				common.SetContextKey(c, constant.ContextKeyAutoGroupIndex, index)
				break
			}
		}
	}
	c.Set("use_channel", []string{})
	if routing := task.PrivateData.AsyncImageRouting; routing != nil {
		if routing.SpecificChannel {
			c.Set("specific_channel_id", strconv.Itoa(task.ChannelId))
		}
		service.RestoreChannelAffinitySkipRetry(c, routing.SkipRetry)
	}
	defer common.CleanupBodyStorage(c)

	priceData := restoreAsyncImagePrice(task.PrivateData.AsyncImagePrice)
	relayInfo := &relaycommon.RelayInfo{
		TokenId: task.PrivateData.TokenId, TokenKey: token.Key, UserId: task.UserId,
		UsingGroup: task.Group, UserGroup: user.Group, StartTime: time.Now(),
		TokenGroup: tokenGroup, TokenUnlimited: token.UnlimitedQuota,
		UserQuota: user.Quota, UserEmail: user.Email, UserSetting: user.GetSetting(),
		RelayMode: relayconstant.RelayModeImagesGenerations, RelayFormat: relaytypes.RelayFormatOpenAIImage,
		OriginModelName: task.Properties.OriginModelName, RequestURLPath: "/v1/images/generations",
		Request: &imageRequest, PriceData: priceData, FinalPreConsumedQuota: task.Quota,
		BillingSource: task.PrivateData.BillingSource, SubscriptionId: task.PrivateData.SubscriptionId,
		TieredBillingSnapshot: task.PrivateData.TieredBilling, BillingRequestInput: task.PrivateData.BillingRequest,
	}
	usage, apiErr := executeAsyncImageWithRetry(c, relayInfo, initialChannel)
	if apiErr != nil {
		fail(apiErr)
		return
	}

	result := append([]byte(nil), recorder.Body.Bytes()...)
	settlementOwned, err := model.BeginAsyncImageSettlement(task.TaskID, runnerID, result)
	if err != nil || !settlementOwned {
		logger.LogWarn(ctx, fmt.Sprintf("begin async image settlement task=%s owned=%t err=%v", task.TaskID, settlementOwned, err))
		return
	}
	task.BillingStatus = "settling"
	task.AsyncImageResult = result
	// Settlement follows the sync ImageHelper tail: the worker already
	// pre-consumed at submit, so PostTextConsumeQuota settles the delta via
	// the FinalPreConsumedQuota fallback (Billing is nil here) without a
	// second pre-consume. task.Quota is only the display record.
	logContent := buildAsyncImageLogContent(&imageRequest, relayInfo)
	service.PostTextConsumeQuota(c, relayInfo, usage, logContent)
	actualQuota := resolveAsyncImageActualQuota(relayInfo, usage)
	task.Quota = actualQuota
	if err := task.UpdateQuota(); err != nil {
		logger.LogWarn(ctx, fmt.Sprintf("update async image quota task=%s: %v", task.TaskID, err))
	}
	completedAt := time.Now().Unix()
	won, err := model.FinishAsyncImageTask(task.TaskID, runnerID, model.TaskStatusSuccess, result, "", completedAt, completedAt+int64(asyncImageRetentionDuration().Seconds()))
	if err != nil || !won {
		logger.LogWarn(ctx, fmt.Sprintf("finish async image success task=%s won=%t err=%v", task.TaskID, won, err))
	}
}

func executeAsyncImageWithRetry(c *gin.Context, relayInfo *relaycommon.RelayInfo, initialChannel *model.Channel) (*dto.Usage, *relaytypes.NewAPIError) {
	retryParam := &service.RetryParam{
		Ctx:         c,
		TokenGroup:  relayInfo.TokenGroup,
		ModelName:   relayInfo.OriginModelName,
		RequestPath: c.Request.URL.Path,
		Retry:       common.GetPointer(0),
	}
	relayInfo.RetryIndex = 0
	relayInfo.LastError = nil
	// Per-request billing counters. Each attempt refreshes ImageRequestCount
	// from its validated outbound body; the submit-time pre-consume is reused
	// and never re-reserved here.
	relayInfo.BillingImageCount = nil
	relayInfo.ImageRequestCount = 0

	var usage *dto.Usage
	var apiErr *relaytypes.NewAPIError
	for ; retryParam.GetRetry() <= common.RetryTimes; retryParam.IncreaseRetry() {
		relayInfo.RetryIndex = retryParam.GetRetry()
		channel, channelErr := selectAsyncImageChannel(c, relayInfo, retryParam, initialChannel)
		if channelErr != nil {
			apiErr = channelErr
			break
		}

		appendAsyncImageUsedChannel(c, channel.Id)
		usage, apiErr = executeAsyncImageSingleAttempt(c, relayInfo)
		if apiErr == nil {
			relayInfo.LastError = nil
			return usage, nil
		}

		apiErr = service.NormalizeViolationFeeError(apiErr)
		relayInfo.LastError = apiErr
		logAsyncImageChannelError(c, channel, apiErr)
		if !service.ShouldRetryRelay(c, apiErr, common.RetryTimes-retryParam.GetRetry()) {
			break
		}
	}
	return usage, apiErr
}

// executeAsyncImageSingleAttempt performs one image relay without billing.
// It mirrors the request-construction segment of the sync ImageHelper
// (conversion → DoRequest → DoResponse, including request-plugin and outbound
// quantity validation) but deliberately skips PrepareImageBillingForRequest:
// the task pre-consumed at submit, and re-reserving here would double-charge.
// Settlement happens once in the caller via PostTextConsumeQuota. The upstream
// response is written to c.Writer (the recorder), so recorder.Body.Bytes()
// stays the source of the persisted result.
func executeAsyncImageSingleAttempt(c *gin.Context, info *relaycommon.RelayInfo) (*dto.Usage, *relaytypes.NewAPIError) {
	info.InitChannelMeta(c)

	imageReq, ok := info.Request.(*dto.ImageRequest)
	if !ok {
		return nil, relaytypes.NewErrorWithStatusCode(fmt.Errorf("invalid request type, expected dto.ImageRequest, got %T", info.Request), relaytypes.ErrorCodeInvalidRequest, http.StatusBadRequest, relaytypes.ErrOptionWithSkipRetry())
	}

	request, err := common.DeepCopy(imageReq)
	if err != nil {
		return nil, relaytypes.NewError(fmt.Errorf("failed to copy request to ImageRequest: %w", err), relaytypes.ErrorCodeInvalidRequest, relaytypes.ErrOptionWithSkipRetry())
	}

	err = helper.ModelMappedHelper(c, info, request)
	if err != nil {
		return nil, relaytypes.NewError(err, relaytypes.ErrorCodeChannelModelMappedError, relaytypes.ErrOptionWithSkipRetry())
	}

	adaptor := GetAdaptor(info.ApiType)
	if adaptor == nil {
		return nil, relaytypes.NewError(fmt.Errorf("invalid api type: %d", info.ApiType), relaytypes.ErrorCodeInvalidApiType, relaytypes.ErrOptionWithSkipRetry())
	}
	adaptor.Init(info)
	imageCount, err := request.ImageCount(false)
	if err != nil {
		return nil, relaytypes.NewErrorWithStatusCode(err, relaytypes.ErrorCodeInvalidRequest, http.StatusBadRequest, relaytypes.ErrOptionWithSkipRetry())
	}

	var requestBody io.Reader
	var jsonData []byte
	var outbound struct {
		N *uint `json:"n"`
	}
	validateQuantity := false

	if model_setting.GetGlobalSettings().PassThroughRequestEnabled || info.ChannelSetting.PassThroughBodyEnabled {
		storage, err := common.GetBodyStorage(c)
		if err != nil {
			return nil, relaytypes.NewErrorWithStatusCode(err, relaytypes.ErrorCodeReadRequestBodyFailed, http.StatusBadRequest, relaytypes.ErrOptionWithSkipRetry())
		}
		if newAPIError := requestplugin.PassThrough(c, info, storage); newAPIError != nil {
			return nil, newAPIError
		}
		if !strings.Contains(c.Request.Header.Get("Content-Type"), "multipart/form-data") {
			counter, countsOwnMember := adaptor.(outboundImageCounter)
			switch {
			case countsOwnMember:
				var raw []byte
				raw, err = storage.Bytes()
				if err == nil {
					err = common.Unmarshal(raw, &outbound)
				}
				if err == nil {
					outbound.N, err = counter.OutboundImageCount(raw)
				}
			case storage.IsDisk():
				reader, readErr := storage.NewReader()
				if readErr != nil {
					return nil, relaytypes.NewErrorWithStatusCode(readErr, relaytypes.ErrorCodeReadRequestBodyFailed, http.StatusBadRequest, relaytypes.ErrOptionWithSkipRetry())
				}
				err = common.DecodeJsonBody(reader, &outbound)
				_ = reader.Close()
			default:
				var raw []byte
				raw, err = storage.Bytes()
				if err == nil {
					err = common.Unmarshal(raw, &outbound)
				}
			}
			if err != nil {
				return nil, relaytypes.NewErrorWithStatusCode(fmt.Errorf("invalid image billing parameters: %w", err), relaytypes.ErrorCodeInvalidRequest, http.StatusBadRequest, relaytypes.ErrOptionWithSkipRetry())
			}
			validateQuantity = true
			if common.DebugEnabled {
				if raw, readErr := storage.Bytes(); readErr == nil {
					logger.LogDebug(c, "image request body: %s", raw)
				}
			}
		}
		requestBody = common.NewReplayableBodyReader(storage)
	} else {
		convertedRequest, err := adaptor.ConvertImageRequest(c, info, *request)
		if err != nil {
			var apiErr *relaytypes.NewAPIError
			if errors.As(err, &apiErr) {
				return nil, apiErr
			}
			return nil, newConvertRequestFailedError(c, info, err)
		}
		relaycommon.AppendRequestConversionFromRequest(info, convertedRequest)

		switch convertedRequest.(type) {
		case *bytes.Buffer:
			if newAPIError := requestplugin.PassThrough(c, info, nil); newAPIError != nil {
				return nil, newAPIError
			}
			requestBody = convertedRequest.(io.Reader)
		default:
			jsonData, err = common.Marshal(convertedRequest)
			if err != nil {
				return nil, relaytypes.NewError(err, relaytypes.ErrorCodeConvertRequestFailed, relaytypes.ErrOptionWithSkipRetry())
			}

			var outboundErr *relaytypes.NewAPIError
			if jsonData, outboundErr = requestplugin.Outbound(c, info, jsonData); outboundErr != nil {
				return nil, outboundErr
			}
			// apply param override
			if len(info.ParamOverride) > 0 {
				jsonData, err = relaycommon.ApplyParamOverrideWithRelayInfo(jsonData, info)
				if err != nil {
					return nil, newAPIErrorFromParamOverride(err)
				}
			}
			if newAPIError := requestplugin.Egress(c, info, jsonData); newAPIError != nil {
				return nil, newAPIError
			}

		}
	}
	if jsonData != nil {
		err := common.Unmarshal(jsonData, &outbound)
		if counter, ok := adaptor.(outboundImageCounter); ok && err == nil {
			outbound.N, err = counter.OutboundImageCount(jsonData)
		}
		if err != nil {
			return nil, relaytypes.NewErrorWithStatusCode(fmt.Errorf("invalid image billing parameters: %w", err), relaytypes.ErrorCodeInvalidRequest, http.StatusBadRequest, relaytypes.ErrOptionWithSkipRetry())
		}
		validateQuantity = true
	}
	if validateQuantity {
		quantityRequest := dto.ImageRequest{N: outbound.N}
		if quantityRequest.N == nil {
			quantityRequest.N = common.GetPointer(uint(imageCount))
		}
		imageCount, err = quantityRequest.ImageCount(false)
		if err != nil {
			return nil, relaytypes.NewErrorWithStatusCode(err, relaytypes.ErrorCodeInvalidRequest, http.StatusBadRequest, relaytypes.ErrOptionWithSkipRetry())
		}
	}
	// Record the validated outbound quantity for settlement only. Token-only
	// tiered expressions ignore the count, so leave ImageRequestCount at zero
	// for them exactly like PrepareImageBillingForRequest does.
	if snap := info.TieredBillingSnapshot; !(snap != nil && snap.BillingMode == "tiered_expr" && snap.EstimatedImageCount == nil) {
		info.ImageRequestCount = imageCount
		if info.TieredBillingSnapshot == nil || info.TieredBillingSnapshot.BillingMode != "tiered_expr" {
			if info.PriceData.UsePrice {
				info.PriceData.AddOtherRatio("n", float64(imageCount))
			} else {
				info.PriceData.AddOtherRatio("n", 1)
			}
		}
	}
	if jsonData != nil {
		logger.LogDebug(c, "image request body: %s", jsonData)
		body, closer, err := relaycommon.NewOutboundJSONBody(jsonData)
		if err != nil {
			return nil, relaytypes.NewError(err, relaytypes.ErrorCodeConvertRequestFailed, relaytypes.ErrOptionWithSkipRetry())
		}
		defer closer.Close()
		requestBody = body
	}

	statusCodeMappingStr := c.GetString("status_code_mapping")

	resp, err := adaptor.DoRequest(c, info, requestBody)
	if err != nil {
		return nil, relaytypes.NewOpenAIError(err, relaytypes.ErrorCodeDoRequestFailed, http.StatusInternalServerError)
	}
	var httpResp *http.Response
	if resp != nil {
		httpResp = resp.(*http.Response)
		info.IsStream = info.IsStream || strings.HasPrefix(httpResp.Header.Get("Content-Type"), "text/event-stream")
		if httpResp.StatusCode != http.StatusOK {
			if httpResp.StatusCode == http.StatusCreated && info.ApiType == constant.APITypeReplicate {
				httpResp.StatusCode = http.StatusOK
			} else {
				newAPIError := service.RelayErrorHandler(c.Request.Context(), httpResp, false)
				// reset status code 重置状态码
				service.ResetStatusCode(newAPIError, statusCodeMappingStr)
				return nil, newAPIError
			}
		}
	}

	usage, newAPIError := adaptor.DoResponse(c, httpResp, info)
	if newAPIError != nil {
		// reset status code 重置状态码
		service.ResetStatusCode(newAPIError, statusCodeMappingStr)
		return nil, newAPIError
	}

	if usage.(*dto.Usage).TotalTokens == 0 {
		usage.(*dto.Usage).TotalTokens = 1
	}
	if usage.(*dto.Usage).PromptTokens == 0 {
		usage.(*dto.Usage).PromptTokens = 1
	}

	return usage.(*dto.Usage), nil
}

// buildAsyncImageLogContent mirrors the sync ImageHelper tail: the settled
// count prefers the response-derived BillingImageCount, then the validated
// outbound RequestedImageCount, then the priced OtherRatios n.
func buildAsyncImageLogContent(request *dto.ImageRequest, info *relaycommon.RelayInfo) []*common.Message {
	imageN := info.RequestedImageCount()
	if info.BillingImageCount != nil {
		imageN = *info.BillingImageCount
	} else if count, ok := info.PriceData.OtherRatios()["n"]; ok && info.PriceData.UsePrice && count >= 1 && count <= float64(dto.MaxImageN) {
		imageN = int(count + 0.5)
	}

	quality := "standard"
	size := ""
	if request != nil {
		size = request.Size
		if request.Quality != "" {
			quality = request.Quality
		}
	}

	var logContent []*common.Message
	if len(size) > 0 {
		logContent = append(logContent, common.NewMessage("Size {{size}}", map[string]any{"size": size}))
	}
	if len(quality) > 0 {
		logContent = append(logContent, common.NewMessage("Quality {{quality}}", map[string]any{"quality": quality}))
	}
	if imageN > 0 {
		logContent = append(logContent, common.NewMessage("Image count {{count}}", map[string]any{"count": imageN}))
	}
	return logContent
}

// resolveAsyncImageActualMoney recomputes the display money for task.Quota
// from the settled usage without touching billing. The real deduction happens
// inside PostTextConsumeQuota (via SettleBilling against FinalPreConsumedQuota);
// this value only updates the task record, so it must never call
// PrepareImageBillingForRequest (which would pre-consume again).
func resolveAsyncImageActualQuota(info *relaycommon.RelayInfo, usage *dto.Usage) decimal.Decimal {
	preConsumed := info.FinalPreConsumedQuota
	if usage == nil {
		return preConsumed
	}
	prompt := usage.PromptTokens
	completion := usage.CompletionTokens
	if usage.TotalTokens == 0 && prompt == 0 && completion == 0 {
		prompt = 1
	} else {
		if prompt == 0 && usage.TotalTokens == 0 {
			prompt = 1
		}
		if usage.TotalTokens == 0 {
			// Keep TotalTokens floor consistent with ImageHelper for tiered inputs.
			usage = &dto.Usage{
				PromptTokens:     prompt,
				CompletionTokens: completion,
				TotalTokens:      prompt + completion,
			}
		}
	}

	imageN := info.RequestedImageCount()
	if info.BillingImageCount != nil {
		imageN = *info.BillingImageCount
	} else if count, ok := info.PriceData.OtherRatios()["n"]; ok && info.PriceData.UsePrice && count >= 1 && count <= float64(dto.MaxImageN) {
		imageN = int(count + 0.5)
	}
	if imageN < 1 {
		imageN = 1
	}

	// Tiered expressions settle exactly through the snapshot; reuse the same
	// entry point PostTextConsumeQuota uses. Tool-call surcharges on top of a
	// tiered money are intentionally omitted here (image tasks rarely carry
	// them); the consume log remains authoritative.
	if snap := info.TieredBillingSnapshot; snap != nil && snap.BillingMode == "tiered_expr" {
		usedVars := billingexpr.UsedVarsByHash(snap.ExprString, snap.ExprHash)
		params := service.BuildTieredTokenParams(usage, false, usedVars)
		if ok, money, _ := service.TryTieredSettle(info, params); ok {
			return money
		}
		return preConsumed
	}

	groupRatio := info.PriceData.GroupRatioInfo.GroupRatio
	rate := info.BillingRate
	if rate <= 0 {
		rate = operation_setting.GetBillingRate()
	}
	if info.PriceData.UsePrice {
		if info.PriceData.FreeModel || groupRatio == 0 || info.PriceData.ModelPrice == 0 {
			return decimal.Zero
		}
		money, moneyClamp := common.MoneyFromDecimalChecked(decimal.NewFromFloat(info.PriceData.ModelPrice).Mul(decimal.NewFromFloat(rate)).Mul(decimal.NewFromFloat(groupRatio)).Mul(decimal.NewFromInt(int64(imageN))))
		if moneyClamp != nil {
			return preConsumed
		}
		return money
	}
	// Ratio billing for images settles on the floored token floor (prompt 1,
	// completion 0) times model/group ratios; upstream cache/image/audio
	// details and tool surcharges are omitted from this display value.
	if info.PriceData.ModelRatio == 0 || groupRatio == 0 {
		return decimal.Zero
	}
	baseTokens := float64(prompt) + float64(completion)*info.PriceData.CompletionRatio
	moneyRaw := decimal.NewFromFloat(baseTokens).Mul(decimal.NewFromFloat(info.PriceData.ModelRatio)).Mul(decimal.NewFromFloat(groupRatio)).Mul(decimal.NewFromFloat(info.PriceData.OtherRatioMultiplier())).Mul(decimal.NewFromFloat(rate)).Mul(decimal.NewFromInt(2)).Div(decimal.NewFromInt(1_000_000))
	money, moneyClamp := common.MoneyFromDecimalChecked(moneyRaw)
	if moneyClamp != nil {
		return preConsumed
	}
	if money.IsZero() {
		money = decimal.NewFromInt(1).Div(decimal.NewFromInt(100000000))
	}
	return money
}

func selectAsyncImageChannel(c *gin.Context, relayInfo *relaycommon.RelayInfo, retryParam *service.RetryParam, initialChannel *model.Channel) (*model.Channel, *relaytypes.NewAPIError) {
	channel := initialChannel
	if channel != nil && retryParam.GetRetry() == 0 {
		if !service.AllowChannelRequest(channel) {
			// The stored channel is over its rate limit. When the task is
			// pinned to it there is nothing else to try: answer 429 without a
			// retry. Otherwise fall back to the normal selection so another
			// channel can take the task.
			if _, specificChannel := c.Get("specific_channel_id"); specificChannel {
				return nil, relaytypes.NewError(service.ErrChannelRateLimited, relaytypes.ErrorCodeChannelRateLimited, relaytypes.ErrOptionWithSkipRetry(), relaytypes.ErrOptionWithStatusCode(http.StatusTooManyRequests))
			}
			channel = nil
		}
	}
	if retryParam.GetRetry() > 0 || channel == nil {
		if _, specificChannel := c.Get("specific_channel_id"); specificChannel {
			return nil, relaytypes.NewError(fmt.Errorf("specified channel is unavailable"), relaytypes.ErrorCodeGetChannelFailed, relaytypes.ErrOptionWithSkipRetry())
		}
		if service.ShouldSkipRetryAfterChannelAffinityFailure(c) {
			return nil, relaytypes.NewError(fmt.Errorf("affinity channel is unavailable and retry is disabled"), relaytypes.ErrorCodeGetChannelFailed, relaytypes.ErrOptionWithSkipRetry())
		}
		var selectGroup string
		var err error
		channel, selectGroup, err = service.CacheGetRandomSatisfiedChannel(retryParam)
		if err != nil {
			if errors.Is(err, service.ErrChannelRateLimited) {
				return nil, relaytypes.NewError(err, relaytypes.ErrorCodeChannelRateLimited, relaytypes.ErrOptionWithSkipRetry(), relaytypes.ErrOptionWithStatusCode(http.StatusTooManyRequests))
			}
			return nil, relaytypes.NewError(fmt.Errorf("获取分组 %s 下模型 %s 的可用渠道失败（retry）: %s", selectGroup, relayInfo.OriginModelName, err.Error()), relaytypes.ErrorCodeGetChannelFailed, relaytypes.ErrOptionWithSkipRetry())
		}
		if channel == nil {
			return nil, relaytypes.NewError(fmt.Errorf("分组 %s 下模型 %s 的可用渠道不存在（retry）", selectGroup, relayInfo.OriginModelName), relaytypes.ErrorCodeGetChannelFailed, relaytypes.ErrOptionWithSkipRetry())
		}
		relayInfo.PriceData.GroupRatioInfo = helper.HandleGroupRatio(c, relayInfo)
	}

	if apiErr := middleware.SetupContextForSelectedChannel(c, channel, relayInfo.OriginModelName); apiErr != nil {
		return nil, apiErr
	}
	if err := service.RefreshTieredBillingForSelectedGroup(relayInfo); err != nil {
		return nil, relaytypes.NewErrorWithStatusCode(err, relaytypes.ErrorCodeModelPriceError, http.StatusBadRequest, relaytypes.ErrOptionWithSkipRetry())
	}
	return channel, nil
}

func appendAsyncImageUsedChannel(c *gin.Context, channelID int) {
	usedChannels := c.GetStringSlice("use_channel")
	c.Set("use_channel", append(usedChannels, strconv.Itoa(channelID)))
}

func logAsyncImageChannelError(c *gin.Context, channel *model.Channel, apiErr *relaytypes.NewAPIError) {
	if channel == nil || apiErr == nil {
		return
	}
	logger.LogError(c, fmt.Sprintf("channel error (channel #%d, status code: %d): %s", channel.Id, apiErr.StatusCode, common.LocalLogPreview(apiErr.Error())))
	if service.ShouldDisableChannel(apiErr) && channel.GetAutoBan() {
		channelError := *relaytypes.NewChannelError(
			channel.Id, channel.Type, channel.Name, channel.ChannelInfo.IsMultiKey,
			common.GetContextKeyString(c, constant.ContextKeyChannelKey), channel.GetAutoBan(),
		)
		gopool.Go(func() {
			service.DisableChannel(channelError, apiErr.ErrorWithStatusCode())
		})
	}
}

func restoreAsyncImagePrice(snapshot *model.AsyncImagePriceSnapshot) types.PriceData {
	if snapshot == nil {
		return types.PriceData{}
	}
	priceData := types.PriceData{
		ModelPrice: snapshot.ModelPrice, ModelRatio: snapshot.ModelRatio,
		CompletionRatio: snapshot.CompletionRatio, CacheRatio: snapshot.CacheRatio,
		CacheCreationRatio: snapshot.CacheCreationRatio, CacheCreation5mRatio: snapshot.CacheCreation5mRatio,
		CacheCreation1hRatio: snapshot.CacheCreation1hRatio, ImageRatio: snapshot.ImageRatio,
		AudioRatio: snapshot.AudioRatio, AudioCompletionRatio: snapshot.AudioCompletionRatio,
		UsePrice:       snapshot.UsePrice,
		GroupRatioInfo: types.GroupRatioInfo{GroupRatio: snapshot.GroupRatio, GroupSpecialRatio: snapshot.GroupSpecialRatio, HasSpecialRatio: snapshot.HasSpecialRatio},
	}
	for key, ratio := range snapshot.OtherRatios {
		priceData.AddOtherRatio(key, ratio)
	}
	return priceData
}

func asyncImageUpstreamTimeout() time.Duration {
	seconds := operation_setting.GetAsyncImageSetting().UpstreamTimeoutSeconds
	return time.Duration(seconds) * time.Second
}

func asyncImageRetentionDuration() time.Duration {
	hours := operation_setting.GetAsyncImageSetting().TaskRetentionHours
	return time.Duration(hours) * time.Hour
}

func runAsyncImageCleanup() {
	ticker := time.NewTicker(asyncImageCleanupInterval)
	defer ticker.Stop()
	for range ticker.C {
		for {
			deleted, err := model.DeleteExpiredAsyncImageTasks(time.Now().Unix(), asyncImageCleanupBatch)
			if err != nil {
				logger.LogWarn(context.Background(), fmt.Sprintf("cleanup async image tasks failed: %v", err))
				break
			}
			if deleted < asyncImageCleanupBatch {
				break
			}
		}
	}
}
