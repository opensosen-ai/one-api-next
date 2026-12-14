package payment

import (
	"errors"

	"github.com/perryles/one-api-next/model"
)

// alipayChannel 通过易支付（EZFP）V2 RSA 接口发起「支付宝」支付。
// 该通道不再直连支付宝开放平台，而是复用易支付的统一下单接口，
// 提交时 type=alipay。配置见 system_settings：
//   - payment.alipay.enabled -> {"enabled": bool}
//   - payment.alipay.config  -> ezfpConfig 字段（pid / 私钥 / 平台公钥 / 通知地址 ...）
//
// 版本: v0.0.25
// 日期: 2026-12-14
// 作者: opencode
type alipayChannel struct{}

func init() {
	RegisterChannel(&alipayChannel{})
}

func (*alipayChannel) Name() string { return model.OrderPayMethodAlipay }

func (*alipayChannel) IsEnabled() (bool, error) {
	return SettingsBool(model.SystemSettingKeyAlipayEnabled)
}

// PrePay 调用易支付统一下单，返回二维码链接或跳转地址。
// PrePay calls the EZFP unified order API and returns a QR / redirect URL.
func (c *alipayChannel) PrePay(orderNo string, amount float64, subject, clientIP string) (*PrePayResult, error) {
	enabled, err := c.IsEnabled()
	if err != nil {
		return nil, err
	}
	if !enabled {
		return nil, errors.New("支付宝未启用")
	}
	client, err := newEZFPClient(model.SystemSettingKeyAlipayConfig, "alipay")
	if err != nil {
		return nil, err
	}
	return client.createOrder(orderNo, amount, subject, clientIP)
}

// VerifyNotify 校验易支付异步通知（GET query 参数）。
// VerifyNotify verifies the EZFP async notification (GET query params).
func (c *alipayChannel) VerifyNotify(payload []byte) (*NotifyResult, error) {
	client, err := newEZFPClient(model.SystemSettingKeyAlipayConfig, "alipay")
	if err != nil {
		return nil, err
	}
	return client.verifyNotify(payload)
}
