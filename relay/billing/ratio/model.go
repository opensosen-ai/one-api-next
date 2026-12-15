package ratio

import (
	"fmt"
	"math"
	"strings"

	"github.com/perryles/one-api-next/common/config"
	"github.com/perryles/one-api-next/common/logger"
	"github.com/perryles/one-api-next/model"
)

const Million = 1_000_000.0

type PriceResult struct {
	InputPrice      float64
	OutputPrice     float64
	CachedPrice     float64
	PerRequestPrice float64
	BillingType     string
	Discount        float64
	Found           bool
}

// IsFree 判断该模型定价是否为「完全免费」（所有单价均为 0）。
// 完全免费的模型不预扣、不扣保底额度，也不校验余额。
// 版本: v0.0.25
// 日期: 2026-12-15
func (p *PriceResult) IsFree() bool {
	if p == nil {
		return false
	}
	if p.BillingType == model.BillingTypePerRequest {
		return p.PerRequestPrice <= 0
	}
	return p.InputPrice <= 0 && p.OutputPrice <= 0 && p.CachedPrice <= 0
}

func GetModelPrice(modelName string, fallbackModelNames ...string) (*PriceResult, error) {
	tryModelName := modelName
	if strings.HasPrefix(tryModelName, "qwen-") && strings.HasSuffix(tryModelName, "-internet") {
		tryModelName = strings.TrimSuffix(tryModelName, "-internet")
	}
	if strings.HasPrefix(tryModelName, "command-") && strings.HasSuffix(tryModelName, "-internet") {
		tryModelName = strings.TrimSuffix(tryModelName, "-internet")
	}

	mp, found := model.GetModelPrice(tryModelName)
	if !found {
		mp = model.FindModelPriceByPattern(tryModelName)
	}
	if mp == nil {
		for _, fallback := range fallbackModelNames {
			fb := fallback
			if strings.HasPrefix(fb, "qwen-") && strings.HasSuffix(fb, "-internet") {
				fb = strings.TrimSuffix(fb, "-internet")
			}
			if strings.HasPrefix(fb, "command-") && strings.HasSuffix(fb, "-internet") {
				fb = strings.TrimSuffix(fb, "-internet")
			}
			mp, found = model.GetModelPrice(fb)
			if !found {
				mp = model.FindModelPriceByPattern(fb)
			}
			if mp != nil {
				break
			}
		}
	}
	if mp == nil {
		names := append([]string{modelName}, fallbackModelNames...)
		return nil, fmt.Errorf("model price not found for model(s): %v; please add a price entry for either the mapped model name or the original request model name", names)
	}
	return &PriceResult{
		InputPrice:      mp.InputPrice,
		OutputPrice:     mp.OutputPrice,
		CachedPrice:     mp.CachedPrice,
		PerRequestPrice: mp.PerRequestPrice,
		BillingType:     mp.BillingType,
		Found:           true,
	}, nil
}

func GetGroupDiscount(groupName string, modelName string, fallbackModelNames ...string) float64 {
	discount := model.GetGroupDiscount(groupName, modelName)
	if discount != 1.0 {
		return discount
	}
	for _, fallback := range fallbackModelNames {
		discount = model.GetGroupDiscount(groupName, fallback)
		if discount != 1.0 {
			return discount
		}
	}
	return 1.0
}

func CalculateTokenQuota(inputPrice float64, outputPrice float64, cachedPrice float64, promptTokens int, completionTokens int, cachedTokens int, groupDiscount float64) int64 {
	if groupDiscount == 0 {
		groupDiscount = 1.0
	}
	inputTokens := promptTokens - cachedTokens
	quota := (inputPrice*float64(inputTokens) + outputPrice*float64(completionTokens) + cachedPrice*float64(cachedTokens)) * groupDiscount / Million * config.QuotaPerUnit
	// 用 math.Round 而非直接截断：前端/管理端也用 Round（model.YuanToQuota、
	// utils/quota.js），两端取整口径必须一致，否则同一笔消费会相差 1 微元。
	result := int64(math.Round(quota))
	// 1 微元保底只适用于「有价」模型；三档单价全为 0 的免费模型必须返回 0，
	// 否则「0 元免费」模型仍会被扣 1 微元。
	// The 1-micro-quota floor applies only to priced models; an all-zero
	// (free) model must settle at 0 so "free" really means free.
	isFree := inputPrice <= 0 && outputPrice <= 0 && cachedPrice <= 0
	if result <= 0 && !isFree && (promptTokens+completionTokens) > 0 {
		result = 1
	}
	return result
}

func CalculatePerRequestQuota(perRequestPrice float64, sizeRatio float64, n int, groupDiscount float64) int64 {
	if groupDiscount == 0 {
		groupDiscount = 1.0
	}
	if n <= 0 {
		n = 1
	}
	quota := perRequestPrice * sizeRatio * float64(n) * groupDiscount * config.QuotaPerUnit
	// 同 CalculateTokenQuota：统一用 math.Round，与前端/管理端取整口径一致。
	result := int64(math.Round(quota))
	// 单价为 0 的按次模型视为完全免费，不应用 1 微元保底。
	if result <= 0 && perRequestPrice > 0 {
		result = 1
	}
	return result
}

func QuotaToUnit(quota int64) float64 {
	return float64(quota) / config.QuotaPerUnit
}

func ModelPriceExists(modelName string) bool {
	_, err := GetModelPrice(modelName)
	return err == nil
}

// GetModelRatio remains for backward compatibility with billing.go PostConsumeQuota
func GetModelRatio(name string, channelType int) float64 {
	logger.SysError("GetModelRatio is deprecated, use GetModelPrice instead")
	return 1
}

func GetCompletionRatio(name string, channelType int) float64 {
	logger.SysError("GetCompletionRatio is deprecated, use GetModelPrice instead")
	return 1
}