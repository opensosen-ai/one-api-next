package controller

import (
	"bytes"
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/perryles/one-api-next/common/payment"
	"github.com/perryles/one-api-next/model"
)

// processNotify 读取原始回调数据、验签、标记订单已支付并激活套餐/充值。
// 易支付（EZFP）的异步通知与页面跳转通知均以 GET + query 参数下发，
// 因此这里优先取 URL RawQuery；若为空再回退读取请求体（兼容 POST 形态）。
//
// EZFP sends both notify_url and return_url callbacks as GET requests
// carrying query parameters, so we read RawQuery first and fall back to
// the request body for POST-style callbacks.
//
// 版本: v0.0.25
// 日期: 2026-12-14
// 作者: opencode
func processNotify(c *gin.Context, payMethod string) (string, error) {
	ch, err := payment.New(payMethod)
	if err != nil {
		return "", err
	}
	raw := c.Request.URL.RawQuery
	if raw == "" {
		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			return "", err
		}
		raw = string(body)
	}
	if raw == "" {
		return "", errors.New("回调数据为空")
	}
	notif, err := ch.VerifyNotify([]byte(raw))
	if err != nil {
		return "", err
	}
	if !notif.Paid {
		return "", errors.New("payment not marked paid by channel")
	}
	order, err := model.GetOrderByOrderNo(notif.OutTradeNo)
	if err != nil {
		return "", err
	}
	if order.Amount > 0 && notif.Amount > 0 && notif.Amount != order.Amount {
		return "", errors.New("amount mismatch")
	}
	// 根据订单类型分发到不同的激活逻辑
	// - type=1: 套餐订阅，激活套餐
	// - type=2: 在线充值，给用户加 quota
	if order.Type == model.OrderTypeTopup {
		if err := model.ActivateTopupByOrder(order); err != nil {
			return "", err
		}
	} else {
		if err := model.ActivatePackageByOrder(order, model.OrderUpgradeModeStack); err != nil {
			return "", err
		}
	}
	// 易支付要求收到通知后返回 success 表示已接收。
	return "success", nil
}

// WechatNotify handles GET/POST /api/payment/wechat/notify (no auth; public).
// 易支付微信通道回调入口。
func WechatNotify(c *gin.Context) {
	body, err := processNotify(c, model.OrderPayMethodWechat)
	if err != nil {
		// 易支付在未收到 success 时会重试，这里返回 fail 触发重试。
		c.String(http.StatusOK, "fail")
		return
	}
	c.String(http.StatusOK, body) // "success"
}

// AlipayNotify handles GET/POST /api/payment/alipay/notify (no auth; public).
// 易支付支付宝通道回调入口。
func AlipayNotify(c *gin.Context) {
	body, err := processNotify(c, model.OrderPayMethodAlipay)
	if err != nil {
		c.String(http.StatusOK, "fail")
		return
	}
	c.String(http.StatusOK, body) // "success"
}

// MockPayRequest is the body of POST /api/payment/mock/notify (root).
type MockPayRequest struct {
	OrderNo string `json:"order_no"`
	Status  int    `json:"status"` // 1=paid, 3=refunded
}

// GetPaymentStatus handles GET /api/payment/status (public).
// Returns the enabled status of every registered payment channel so
// the user-facing pages can decide whether to show the purchase UI or
// short-circuit with an error message.
//
// Response shape:
//
//	{
//	  "success": true,
//	  "data": {
//	    "any_enabled": bool,
//	    "methods": [{ "name": "wechat", "label": "微信支付", "enabled": true }, ...]
//	  }
//	}
func GetPaymentStatus(c *gin.Context) {
	anyEnabled, methods, _ := payment.AnyChannelEnabled()
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data": gin.H{
			"any_enabled": anyEnabled,
			"methods":     methods,
		},
	})
}

// noPaymentEnabledMsg is the user-facing error returned by both
// CreatePlanOrder and PayMyOrder when the admin has not enabled any
// payment channel.
const noPaymentEnabledMsg = "系统尚未开通任何支付通道，请设置后开启支付"

// MockPay handles POST /api/payment/mock/notify (root).
// Used by tests / manual operations to mark an order paid without
// going through a real payment channel.
func MockPay(c *gin.Context) {
	var req MockPayRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "无效的参数"})
		return
	}
	if req.OrderNo == "" {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "order_no 不能为空"})
		return
	}
	order, err := model.GetOrderByOrderNo(req.OrderNo)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "订单不存在"})
		return
	}
	switch req.Status {
	case 1:
		// 版本 v0.0.10 2026-09-06: 按订单类型分发到不同的激活路径
		var activateErr error
		var activateMsg string
		if order.Type == model.OrderTypeTopup {
			activateErr = model.ActivateTopupByOrder(order)
			activateMsg = "订单已支付，余额已到账"
		} else {
			activateErr = model.ActivatePackageByOrder(order, model.OrderUpgradeModeStack)
			activateMsg = "订单已支付，套餐已激活"
		}
		if activateErr != nil {
			c.JSON(http.StatusOK, gin.H{"success": false, "message": "激活失败: " + activateErr.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"success": true, "message": activateMsg})
	case 3:
		if err := model.MarkOrderRefunded(order); err != nil {
			c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"success": true, "message": "订单已标记为退款"})
	default:
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "不支持的状态值（仅支持 1 或 3）"})
	}
	_ = bytes.NewBuffer(nil) // keep imports happy if unused
}
