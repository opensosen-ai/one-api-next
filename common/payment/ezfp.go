// ezfp.go 易支付（EZFP）V2 RSA 接口客户端。
// EZFP V2 RSA API client (SHA256WithRSA signing, GET notify callbacks).
// 版本: v0.0.25
// 日期: 2026-12-14
// 作者: opencode
package payment

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ezfpDefaultGateway 是易支付平台的默认接口根地址。
// Default EZFP API root; callers may override via config `gateway`.
const ezfpDefaultGateway = "https://www.ezfp.cn"

// ezfpConfig 是易支付 V2 商户配置，两个内置通道（微信 / 支付宝）共用同一结构，
// 仅提交时的 `type` 取值不同（wxpay / alipay）。
// EZFP V2 merchant config shared by the built-in wechat / alipay channels.
type ezfpConfig struct {
	Pid                   string `json:"pid"`                      // 商户 ID / merchant id
	PrivateKey            string `json:"private_key"`              // 商户私钥（签名用，可内联）
	PrivateKeyFile        string `json:"private_key_file"`         // 商户私钥 PEM 路径（优先）
	PlatformPublicKey     string `json:"platform_public_key"`      // 平台公钥（验签用，可内联）
	PlatformPublicKeyFile string `json:"platform_public_key_file"` // 平台公钥 PEM 路径（优先）
	NotifyURL             string `json:"notify_url"`               // 异步通知地址
	ReturnURL             string `json:"return_url"`               // 页面跳转通知地址（可选）
	Gateway               string `json:"gateway"`                  // 接口根地址，默认 https://www.ezfp.cn
	Method                string `json:"method"`                   // 接口类型，默认 web
	Device                string `json:"device"`                   // 设备类型，默认 pc
}

// load 读取并规范化配置：补默认值、按需从文件加载密钥。
// Normalize the config: fill defaults and load PEM keys from files when set.
func (c *ezfpConfig) load() error {
	if c.Pid == "" {
		return errors.New("易支付参数不完整 (pid)")
	}
	// 文件优先于内联值。
	if c.PrivateKey == "" && c.PrivateKeyFile != "" {
		if data, err := os.ReadFile(c.PrivateKeyFile); err == nil {
			c.PrivateKey = string(data)
		}
	}
	if c.PlatformPublicKey == "" && c.PlatformPublicKeyFile != "" {
		if data, err := os.ReadFile(c.PlatformPublicKeyFile); err == nil {
			c.PlatformPublicKey = string(data)
		}
	}
	if c.PrivateKey == "" {
		return errors.New("易支付参数不完整 (private_key)")
	}
	if c.PlatformPublicKey == "" {
		return errors.New("易支付参数不完整 (platform_public_key)")
	}
	if c.Gateway == "" {
		c.Gateway = ezfpDefaultGateway
	}
	c.Gateway = strings.TrimRight(c.Gateway, "/")
	if c.Method == "" {
		c.Method = "web"
	}
	if c.Device == "" {
		c.Device = "pc"
	}
	return nil
}

// loadEZFPConfig 从 system_settings 读取指定通道的易支付配置。
// Read the EZFP config for the given channel from system_settings.
func loadEZFPConfig(settingKey string) (*ezfpConfig, error) {
	var cfg ezfpConfig
	if err := SettingsJSON(settingKey, &cfg); err != nil {
		return nil, fmt.Errorf("未配置易支付参数: %w", err)
	}
	if err := cfg.load(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// ezfpSign 按易支付 V2 规则生成签名：剔除 sign/sign_type 与空值，按参数名
// ASCII 升序拼接为 k=v&k=v，使用商户私钥做 SHA256WithRSA，输出 Base64。
// Build the EZFP V2 signature (SHA256WithRSA, Base64) over the canonical string.
func ezfpSign(params map[string]string, privateKeyPEM string) (string, error) {
	canonical := ezfpCanonical(params)
	priv, err := parseRSAPrivateKey(privateKeyPEM)
	if err != nil {
		return "", err
	}
	hashed := sha256.Sum256([]byte(canonical))
	sig, err := rsa.SignPKCS1v15(rand.Reader, priv, crypto.SHA256, hashed[:])
	if err != nil {
		return "", fmt.Errorf("易支付签名失败: %w", err)
	}
	return base64.StdEncoding.EncodeToString(sig), nil
}

// ezfpVerify 使用平台公钥校验接口返回 / 异步通知的签名。
// Verify a signature with the EZFP platform public key.
func ezfpVerify(params map[string]string, publicKeyPEM string) error {
	sign := params["sign"]
	if sign == "" {
		return errors.New("缺少 sign 字段")
	}
	pub, err := parseRSAPublicKey(publicKeyPEM)
	if err != nil {
		return err
	}
	sig, err := base64.StdEncoding.DecodeString(sign)
	if err != nil {
		return fmt.Errorf("sign 不是合法 Base64: %w", err)
	}
	canonical := ezfpCanonical(params)
	hashed := sha256.Sum256([]byte(canonical))
	if err := rsa.VerifyPKCS1v15(pub, crypto.SHA256, hashed[:], sig); err != nil {
		return errors.New("易支付签名校验失败")
	}
	return nil
}

// ezfpCanonical 拼接待签名字符串：非空参数、剔除 sign/sign_type、
// 按参数名 ASCII 升序、以 & 连接为 k=v。
// Build the canonical signing string per EZFP V2 rules.
func ezfpCanonical(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k, v := range params {
		if k == "sign" || k == "sign_type" {
			continue
		}
		if v == "" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for i, k := range keys {
		if i > 0 {
			b.WriteString("&")
		}
		b.WriteString(k)
		b.WriteString("=")
		b.WriteString(params[k])
	}
	return b.String()
}

// parseRSAPrivateKey 解析 PKCS#1 或 PKCS#8 格式的 RSA 私钥 PEM。
// Parse a PKCS#1 or PKCS#8 PEM-encoded RSA private key.
func parseRSAPrivateKey(pemStr string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(strings.TrimSpace(pemStr)))
	if block == nil {
		return nil, errors.New("商户私钥不是合法的 PEM 格式")
	}
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("解析商户私钥失败: %w", err)
	}
	key, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("商户私钥不是 RSA 类型")
	}
	return key, nil
}

// parseRSAPublicKey 解析 PKIX 或 PKCS#1 格式的 RSA 公钥 PEM。
// Parse a PKIX or PKCS#1 PEM-encoded RSA public key.
func parseRSAPublicKey(pemStr string) (*rsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(strings.TrimSpace(pemStr)))
	if block == nil {
		return nil, errors.New("平台公钥不是合法的 PEM 格式")
	}
	if pub, err := x509.ParsePKIXPublicKey(block.Bytes); err == nil {
		if rsaPub, ok := pub.(*rsa.PublicKey); ok {
			return rsaPub, nil
		}
		return nil, errors.New("平台公钥不是 RSA 类型")
	}
	if rsaPub, err := x509.ParsePKCS1PublicKey(block.Bytes); err == nil {
		return rsaPub, nil
	}
	return nil, errors.New("解析平台公钥失败")
}

// ezfpCreateResponse 是统一下单接口的返回结构。
// Response shape of POST /api/pay/create.
type ezfpCreateResponse struct {
	Code      int    `json:"code"`
	Msg       string `json:"msg"`
	TradeNo   string `json:"trade_no"`
	PayType   string `json:"pay_type"`
	PayInfo   string `json:"pay_info"`
	Timestamp string `json:"timestamp"`
	Sign      string `json:"sign"`
	SignType  string `json:"sign_type"`
}

// ezfpClient 封装一个已加载配置的易支付客户端。
// A configured EZFP client.
type ezfpClient struct {
	cfg *ezfpConfig
	// payType 是该通道提交给易支付的支付方式值（wxpay / alipay）。
	payType string
}

// newEZFPClient 从 system_settings 读取配置并构造客户端。
// Build an EZFP client for the given channel (payType = wxpay / alipay).
func newEZFPClient(settingKey, payType string) (*ezfpClient, error) {
	cfg, err := loadEZFPConfig(settingKey)
	if err != nil {
		return nil, err
	}
	return &ezfpClient{cfg: cfg, payType: payType}, nil
}

// createOrder 调用统一下单接口，返回支付所需信息。
// Call the unified order API and return the payment info to render.
func (e *ezfpClient) createOrder(orderNo string, amount float64, subject, clientIP string) (*PrePayResult, error) {
	if amount <= 0 {
		return nil, errors.New("金额必须大于 0")
	}
	if clientIP == "" {
		clientIP = "127.0.0.1"
	}
	params := map[string]string{
		"pid":          e.cfg.Pid,
		"method":       e.cfg.Method,
		"device":       e.cfg.Device,
		"type":         e.payType,
		"out_trade_no": orderNo,
		"notify_url":   e.cfg.NotifyURL,
		"return_url":   e.cfg.ReturnURL,
		"name":         subject,
		"money":        fmt.Sprintf("%.2f", amount),
		"clientip":     clientIP,
		"timestamp":    strconv.FormatInt(time.Now().Unix(), 10),
		"sign_type":    "RSA",
	}
	sign, err := ezfpSign(params, e.cfg.PrivateKey)
	if err != nil {
		return nil, err
	}
	params["sign"] = sign

	form := url.Values{}
	for k, v := range params {
		if v != "" {
			form.Set(k, v)
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		e.cfg.Gateway+"/api/pay/create", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("构造易支付下单请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("易支付下单请求失败: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取易支付响应失败: %w", err)
	}
	var out ezfpCreateResponse
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("解析易支付响应失败: %w", err)
	}
	if out.Code != 0 {
		return nil, fmt.Errorf("易支付下单失败: code=%d msg=%s", out.Code, out.Msg)
	}
	// 校验返回签名（平台公钥）。
	if out.Sign != "" {
		verifyParams := map[string]string{
			"code":      strconv.Itoa(out.Code),
			"trade_no":  out.TradeNo,
			"pay_type":  out.PayType,
			"pay_info":  out.PayInfo,
			"timestamp": out.Timestamp,
			"sign":      out.Sign,
			"sign_type": out.SignType,
		}
		if err := ezfpVerify(verifyParams, e.cfg.PlatformPublicKey); err != nil {
			return nil, fmt.Errorf("易支付返回验签失败: %w", err)
		}
	}
	return &PrePayResult{
		PayURL:  out.PayInfo,
		QRCode:  out.PayInfo,
		TradeNo: out.TradeNo,
	}, nil
}

// verifyNotify 校验异步通知（GET query 参数）并返回业务字段。
// Verify an EZFP async notification (GET query params) and extract business fields.
func (e *ezfpClient) verifyNotify(payload []byte) (*NotifyResult, error) {
	values, err := url.ParseQuery(string(payload))
	if err != nil {
		return nil, fmt.Errorf("解析易支付回调参数失败: %w", err)
	}
	params := make(map[string]string, len(values))
	for k := range values {
		params[k] = values.Get(k)
	}
	if err := ezfpVerify(params, e.cfg.PlatformPublicKey); err != nil {
		return nil, err
	}
	if params["trade_status"] != "TRADE_SUCCESS" {
		return nil, fmt.Errorf("易支付回调 trade_status=%s", params["trade_status"])
	}
	amount, err := strconv.ParseFloat(params["money"], 64)
	if err != nil {
		return nil, fmt.Errorf("解析易支付回调金额 %q 失败: %w", params["money"], err)
	}
	return &NotifyResult{
		OutTradeNo: params["out_trade_no"],
		TradeNo:    params["trade_no"],
		Amount:     amount,
		Paid:       true,
	}, nil
}

// ezfpNotifyURL 返回指定通道配置的通知地址（用于兜底日志/诊断）。
// Return the configured notify_url for the given channel.
func ezfpNotifyURL(settingKey string) string {
	var cfg ezfpConfig
	_ = SettingsJSON(settingKey, &cfg)
	return cfg.NotifyURL
}
