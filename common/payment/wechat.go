package payment

import (
	"errors"

	"github.com/perryles/one-api-next/model"
)

// wechatChannel 通过易支付（EZFP）V2 RSA 接口发起「微信支付」。
// 该通道不再直连微信商户平台，而是复用易支付的统一下单接口，
// 提交时 type=wxpay。配置见 system_settings：
//   - payment.wechat.enabled -> {"enabled": bool}
//   - payment.wechat.config  -> ezfpConfig 字段（pid / 私钥 / 平台公钥 / 通知地址 ...）
//
// 版本: v0.0.25
// 日期: 2026-12-14
// 作者: opencode
type wechatChannel struct{}

func init() {
	RegisterChannel(&wechatChannel{})
}

func (*wechatChannel) Name() string { return model.OrderPayMethodWechat }

func (*wechatChannel) IsEnabled() (bool, error) {
	return SettingsBool(model.SystemSettingKeyWechatEnabled)
}

// PrePay 调用易支付统一下单，返回二维码链接或跳转地址。
// PrePay calls the EZFP unified order API and returns a QR / redirect URL.
func (c *wechatChannel) PrePay(orderNo string, amount float64, subject, clientIP string) (*PrePayResult, error) {
	enabled, err := c.IsEnabled()
	if err != nil {
		return nil, err
	}
	if !enabled {
		return nil, errors.New("微信支付未启用")
	}
	client, err := newEZFPClient(model.SystemSettingKeyWechatConfig, "wxpay")
	if err != nil {
		return nil, err
	}
	return client.createOrder(orderNo, amount, subject, clientIP)
}

// VerifyNotify 校验易支付异步通知（GET query 参数）。
// VerifyNotify verifies the EZFP async notification (GET query params).
func (c *wechatChannel) VerifyNotify(payload []byte) (*NotifyResult, error) {
	client, err := newEZFPClient(model.SystemSettingKeyWechatConfig, "wxpay")
	if err != nil {
		return nil, err
	}
	return client.verifyNotify(payload)
}
