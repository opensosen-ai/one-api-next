package controller

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/perryles/one-api-next/common/config"
	"github.com/perryles/one-api-next/common/logger"
	dbmodel "github.com/perryles/one-api-next/model"
	"github.com/perryles/one-api-next/relay"
	"github.com/perryles/one-api-next/relay/adaptor"
	"github.com/perryles/one-api-next/relay/adaptor/openai"
	"github.com/perryles/one-api-next/relay/billing"
	billingratio "github.com/perryles/one-api-next/relay/billing/ratio"
	"github.com/perryles/one-api-next/relay/meta"
	"github.com/perryles/one-api-next/relay/schema"
)

func RelayTextHelper(c *gin.Context) *model.ErrorWithStatusCode {
	ctx := c.Request.Context()
	meta := meta.GetByContext(c)
	textRequest, err := getAndValidateTextRequest(c, meta.Mode)
	if err != nil {
		logger.Errorf(ctx, "getAndValidateTextRequest failed: %s", err.Error())
		return openai.ErrorWrapper(err, "invalid_text_request", http.StatusBadRequest)
	}
	meta.IsStream = textRequest.Stream

	meta.OriginModelName = textRequest.Model
	textRequest.Model, _ = getMappedModelName(textRequest.Model, meta.ModelMapping)
	meta.ActualModelName = textRequest.Model
	systemPromptReset := setSystemPrompt(ctx, textRequest, meta.ForcedSystemPrompt)

	priceResult, err := billingratio.GetModelPrice(textRequest.Model, meta.OriginModelName)
	if err != nil {
		return openai.ErrorWrapper(err, "model_price_not_found", http.StatusUnprocessableEntity)
	}
	groupDiscount := billingratio.GetGroupDiscount(meta.Group, textRequest.Model, meta.OriginModelName)

	// Pre-consume amount differs by billing type:
	//   - per_request: the cost is a flat, fully-known price per call, so
	//     pre-consume the exact amount. Settlement then computes the same
	//     amount and the delta is 0 — the balance can never be drained into
	//     the negative by the "estimate now, settle later" mismatch.
	//   - token: the cost depends on the upstream usage, so pre-consume an
	//     estimate and settle the difference afterwards.
	//
	// 预扣口径按计费方式区分：per_request 请求前即可确定精确费用，按按次价格
	// 精确预扣（结算 delta 恒为 0，不会透支）；token 计费则按估算预扣、结算补差。
	promptTokens := getPromptTokens(textRequest, meta.Mode)
	meta.PromptTokens = promptTokens
	var preConsumedQuota int64
	var bizErr *model.ErrorWithStatusCode
	// 完全免费模型（所有单价为 0）：不预扣、不校验余额、不扣保底。
	if priceResult.IsFree() {
		preConsumedQuota = 0
	} else if priceResult.BillingType == dbmodel.BillingTypePerRequest {
		exactQuota := billingratio.CalculatePerRequestQuota(priceResult.PerRequestPrice, 1, 1, groupDiscount)
		preConsumedQuota, bizErr = preConsumeExactQuota(ctx, exactQuota, meta)
	} else {
		ratio := (priceResult.InputPrice + priceResult.OutputPrice) / 2.0 / billingratio.Million * config.QuotaPerUnit
		preConsumedQuota, bizErr = preConsumeQuota(ctx, textRequest, promptTokens, ratio, meta)
	}
	if bizErr != nil {
		logger.Warnf(ctx, "pre-consume quota failed: %+v", *bizErr)
		return bizErr
	}

	adaptor := relay.GetAdaptorByChannelID(meta.ChannelID)
	if adaptor == nil {
		return openai.ErrorWrapper(fmt.Errorf("invalid channel type: %s", meta.ChannelID), "invalid_channel_type", http.StatusBadRequest)
	}
	adaptor.Init(meta)

	requestBody, err := getRequestBody(c, meta, textRequest, adaptor)
	if err != nil {
		return openai.ErrorWrapper(err, "convert_request_failed", http.StatusInternalServerError)
	}

	resp, err := adaptor.DoRequest(c, meta, requestBody)
	if err != nil {
		logger.Errorf(ctx, "DoRequest failed: %s", err.Error())
		return openai.ErrorWrapper(err, "do_request_failed", http.StatusInternalServerError)
	}
	if isErrorHappened(meta, resp) {
		billing.ReturnPreConsumedQuota(ctx, preConsumedQuota, meta.TokenId)
		return RelayErrorHandler(resp)
	}

	usage, respErr := adaptor.DoResponse(c, resp, meta)
	if respErr != nil {
		logger.Errorf(ctx, "respErr is not nil: %+v", respErr)
		billing.ReturnPreConsumedQuota(ctx, preConsumedQuota, meta.TokenId)
		return respErr
	}
	go postConsumeQuota(ctx, usage, meta, textRequest, preConsumedQuota, priceResult, groupDiscount, systemPromptReset)
	return nil
}

func getRequestBody(c *gin.Context, meta *meta.Meta, textRequest *model.GeneralOpenAIRequest, adaptor adaptor.Adaptor) (io.Reader, error) {
	needsConv := false
	if checker, ok := adaptor.(interface{ NeedsRequestBodyConversion() bool }); ok {
		needsConv = checker.NeedsRequestBodyConversion()
	}
	if !config.EnforceIncludeUsage &&
		meta.ChannelID == "openai" &&
		meta.OriginModelName == meta.ActualModelName &&
		!needsConv &&
		meta.ForcedSystemPrompt == "" {
		return c.Request.Body, nil
	}

	var requestBody io.Reader
	convertedRequest, err := adaptor.ConvertRequest(c, meta.Mode, textRequest)
	if err != nil {
		logger.Debugf(c.Request.Context(), "converted request failed: %s\n", err.Error())
		return nil, err
	}
	jsonData, err := json.Marshal(convertedRequest)
	if err != nil {
		logger.Debugf(c.Request.Context(), "converted request json_marshal_failed: %s\n", err.Error())
		return nil, err
	}
	logger.Debugf(c.Request.Context(), "converted request: \n%s", string(jsonData))
	requestBody = bytes.NewBuffer(jsonData)
	return requestBody, nil
}