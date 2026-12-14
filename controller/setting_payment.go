package controller

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/perryles/one-api-next/model"
)

// paymentConfigPayload is the body shape for PUT /api/setting/payment/{wechat|alipay|bank}.
// Files are sent as multipart/form-data; non-file fields are JSON in a
// `config` form value. Cert files are saved to data/payment/<method>/.
type paymentConfigPayload struct {
	Enabled bool                   `json:"enabled"`
	Config  map[string]interface{} `json:"config"`
}

// GetPaymentSettings returns the full payment settings bundle for the
// settings UI.
func GetPaymentSettings(c *gin.Context) {
	keys := []string{
		model.SystemSettingKeyWechatEnabled, model.SystemSettingKeyWechatConfig,
		model.SystemSettingKeyAlipayEnabled, model.SystemSettingKeyAlipayConfig,
		model.SystemSettingKeyBankEnabled, model.SystemSettingKeyBankConfig,
	}
	out := gin.H{}
	for _, k := range keys {
		s, err := model.GetSystemSetting(k)
		if err != nil {
			out[shortKey(k)] = gin.H{"enabled": false, "config": gin.H{}}
			continue
		}
		out[shortKey(k)] = gin.H{
			"enabled":     boolFromJSON(s.Value, "enabled"),
			"config":      jsonRaw(s.Value),
			"description": s.Description,
			"updated_at":  s.UpdatedAt,
		}
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "", "data": out})
}

// PutPaymentMethod handles PUT /api/setting/payment/:method.
// :method is one of wechat, alipay, bank.
// Accepts a JSON body {"enabled": bool, "config": {...}}.
// 密钥（商户私钥 / 平台公钥）以 PEM 文本内联在 config 中传递，不再支持文件上传。
// Keys (merchant private key / platform public key) are passed inline as
// PEM text inside config; file upload is no longer supported.
func PutPaymentMethod(c *gin.Context) {
	method := c.Param("method")
	if !isPaymentMethod(method) {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "未知支付方式: " + method})
		return
	}
	payload, err := readPaymentPayload(c)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "解析配置失败: " + err.Error()})
		return
	}

	configMap := payload.Config
	if configMap == nil {
		configMap = map[string]interface{}{}
	}

	// Persist enabled flag + config object back to system_settings.
	cfg := map[string]interface{}{"enabled": payload.Enabled}
	for k, v := range configMap {
		cfg[k] = v
	}
	cfgJSON, err := jsonMarshalString(cfg)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "序列化配置失败: " + err.Error()})
		return
	}
	enabledJSON, _ := jsonMarshalString(map[string]interface{}{"enabled": payload.Enabled})
	switch method {
	case "wechat":
		if err := model.UpsertSystemSetting(model.SystemSettingKeyWechatEnabled, enabledJSON, model.SystemSettingCategoryPayment, "微信支付开关"); err != nil {
			c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error()})
			return
		}
		if err := model.UpsertSystemSetting(model.SystemSettingKeyWechatConfig, cfgJSON, model.SystemSettingCategoryPayment, "微信支付参数"); err != nil {
			c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error()})
			return
		}
	case "alipay":
		if err := model.UpsertSystemSetting(model.SystemSettingKeyAlipayEnabled, enabledJSON, model.SystemSettingCategoryPayment, "支付宝开关"); err != nil {
			c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error()})
			return
		}
		if err := model.UpsertSystemSetting(model.SystemSettingKeyAlipayConfig, cfgJSON, model.SystemSettingCategoryPayment, "支付宝参数"); err != nil {
			c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error()})
			return
		}
	case "bank":
		if err := model.UpsertSystemSetting(model.SystemSettingKeyBankEnabled, enabledJSON, model.SystemSettingCategoryPayment, "银行转账开关"); err != nil {
			c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error()})
			return
		}
		if err := model.UpsertSystemSetting(model.SystemSettingKeyBankConfig, cfgJSON, model.SystemSettingCategoryPayment, "银行账户信息"); err != nil {
			c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error()})
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "已保存"})
}

// GetPlanSettings returns the plan-operations config (upgrade mode only).
// 版本: v0.0.10
// 日期: 2026-09-06
// 变更: 移除 allow_topup 字段（已迁移至 topup.* 设置，DB 行保留不动）
func GetPlanSettings(c *gin.Context) {
	mode := model.GetSystemSettingString(model.SystemSettingKeyPlanUpgradeMode)
	if mode == "" {
		mode = model.OrderUpgradeModePriceDiff
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data": gin.H{
			"upgrade_mode": mode,
		},
	})
}

type putPlanSettingsReq struct {
	UpgradeMode string `json:"upgrade_mode"`
}

// PutPlanSettings updates the plan-operations config (upgrade mode only).
// 版本: v0.0.10
// 日期: 2026-09-06
func PutPlanSettings(c *gin.Context) {
	var req putPlanSettingsReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "无效的参数"})
		return
	}
	if req.UpgradeMode != model.OrderUpgradeModePriceDiff && req.UpgradeMode != model.OrderUpgradeModeStack {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "upgrade_mode 必须是 price_diff 或 stack"})
		return
	}
	if err := model.UpsertSystemSetting(model.SystemSettingKeyPlanUpgradeMode,
		req.UpgradeMode,
		model.SystemSettingCategoryPlan, "套餐升级模式"); err != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "已保存"})
}

// helpers --------------------------------------------------------

func readPaymentPayload(c *gin.Context) (*paymentConfigPayload, error) {
	// Accept either JSON body or multipart form-data with a "config" field
	// (for compatibility with the file-upload flow).
	ct := c.GetHeader("Content-Type")
	if strings.HasPrefix(ct, "multipart/form-data") {
		raw := c.PostForm("config")
		if raw == "" {
			return nil, errors.New("multipart 缺少 config 字段")
		}
		return parsePaymentPayloadJSON(raw)
	}
	var p paymentConfigPayload
	if err := c.ShouldBindJSON(&p); err != nil {
		return nil, err
	}
	return &p, nil
}

func parsePaymentPayloadJSON(raw string) (*paymentConfigPayload, error) {
	// Try the "double JSON" shape: {"enabled":..., "config":{...}}
	// then the simple shape: {"value":"price_diff"} (used by plan settings)
	// and fall back to that.
	var p paymentConfigPayload
	if err := jsonUnmarshalString(raw, &p); err == nil && (p.Enabled || p.Config != nil) {
		return &p, nil
	}
	var alt struct {
		Value interface{} `json:"value"`
	}
	if err := jsonUnmarshalString(raw, &alt); err == nil {
		// The plan setting uses this shape; payment never does. Pass through
		// as {enabled:false, config:{value:...}} so caller can detect.
		p.Config = map[string]interface{}{"value": alt.Value}
		return &p, nil
	}
	return nil, errors.New("config 不是合法 JSON")
}

func isPaymentMethod(m string) bool {
	switch m {
	case "wechat", "alipay", "bank":
		return true
	}
	return false
}

// shortKey maps "payment.wechat.enabled" -> "wechat_enabled"
func shortKey(k string) string {
	return strings.ReplaceAll(strings.TrimPrefix(k, "payment."), ".", "_")
}

func boolFromJSON(s, field string) bool {
	if s == "" {
		return false
	}
	var v map[string]interface{}
	if err := jsonUnmarshalString(s, &v); err != nil {
		return false
	}
	if b, ok := v[field].(bool); ok {
		return b
	}
	return false
}

func jsonRaw(s string) interface{} {
	if s == "" {
		return map[string]interface{}{}
	}
	var v interface{}
	if err := jsonUnmarshalString(s, &v); err != nil {
		return map[string]interface{}{}
	}
	return v
}
