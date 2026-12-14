// ezfp_test.go 易支付（EZFP）V2 签名/验签与回调解析的单元测试。
// Unit tests for the EZFP V2 signing, verification and notify parsing.
// 版本: v0.0.25
// 日期: 2026-12-14
// 作者: opencode
package payment

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"net/url"
	"testing"
)

// genTestKeyPair 生成一对 RSA 密钥的 PEM 字符串（私钥 PKCS#1、公钥 PKIX）。
// Generate a test RSA key pair as PEM strings (PKCS#1 private, PKIX public).
func genTestKeyPair(t *testing.T) (privPEM, pubPEM string) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("生成测试密钥失败: %v", err)
	}
	privBytes := x509.MarshalPKCS1PrivateKey(key)
	privPEM = string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: privBytes}))
	pubBytes, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatalf("序列化公钥失败: %v", err)
	}
	pubPEM = string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubBytes}))
	return privPEM, pubPEM
}

// TestEZFPCanonical_SortsAndSkipsSign 验证待签名串：剔除 sign/sign_type 与空值、按 ASCII 升序。
func TestEZFPCanonical_SortsAndSkipsSign(t *testing.T) {
	params := map[string]string{
		"pid":       "1001",
		"money":     "1.00",
		"sign":      "SHOULD_BE_EXCLUDED",
		"sign_type": "RSA",
		"empty":     "",
		"name":      "VIP",
	}
	got := ezfpCanonical(params)
	want := "money=1.00&name=VIP&pid=1001"
	if got != want {
		t.Fatalf("canonical 不符: got=%q want=%q", got, want)
	}
}

// TestEZFP_SignVerifyRoundTrip 验证签名后可被对应公钥验签通过。
func TestEZFP_SignVerifyRoundTrip(t *testing.T) {
	privPEM, pubPEM := genTestKeyPair(t)
	params := map[string]string{
		"pid":          "1001",
		"out_trade_no": "TP20261214001",
		"money":        "9.90",
		"trade_status": "TRADE_SUCCESS",
		"timestamp":    "1721206072",
		"sign_type":    "RSA",
	}
	sign, err := ezfpSign(params, privPEM)
	if err != nil {
		t.Fatalf("签名失败: %v", err)
	}
	if sign == "" {
		t.Fatal("签名为空")
	}
	params["sign"] = sign
	if err := ezfpVerify(params, pubPEM); err != nil {
		t.Fatalf("验签应通过，却失败: %v", err)
	}
}

// TestEZFP_Verify_TamperedFails 验证篡改金额后验签必须失败。
func TestEZFP_Verify_TamperedFails(t *testing.T) {
	privPEM, pubPEM := genTestKeyPair(t)
	params := map[string]string{
		"pid":   "1001",
		"money": "9.90",
	}
	sign, err := ezfpSign(params, privPEM)
	if err != nil {
		t.Fatalf("签名失败: %v", err)
	}
	params["sign"] = sign
	params["money"] = "0.01" // 篡改
	if err := ezfpVerify(params, pubPEM); err == nil {
		t.Fatal("篡改金额后验签应失败，却通过了")
	}
}

// TestEZFP_Verify_MissingSign 验证缺少 sign 时报错。
func TestEZFP_Verify_MissingSign(t *testing.T) {
	_, pubPEM := genTestKeyPair(t)
	if err := ezfpVerify(map[string]string{"pid": "1001"}, pubPEM); err == nil {
		t.Fatal("缺少 sign 应报错")
	}
}

// TestEZFPVerifyNotify_Success 验证回调解析：验签 + trade_status + 金额。
func TestEZFPVerifyNotify_Success(t *testing.T) {
	privPEM, pubPEM := genTestKeyPair(t)
	params := map[string]string{
		"pid":          "1001",
		"trade_no":     "2026121422001",
		"out_trade_no": "TP20261214001",
		"type":         "wxpay",
		"money":        "12.34",
		"trade_status": "TRADE_SUCCESS",
		"timestamp":    "1721206072",
		"sign_type":    "RSA",
	}
	sign, err := ezfpSign(params, privPEM)
	if err != nil {
		t.Fatalf("签名失败: %v", err)
	}
	params["sign"] = sign

	// 拼成 GET query 形态（易支付通知即为此形态）。
	q := url.Values{}
	for k, v := range params {
		q.Set(k, v)
	}
	client := &ezfpClient{cfg: &ezfpConfig{Pid: "1001", PlatformPublicKey: pubPEM}, payType: "wxpay"}
	notif, err := client.verifyNotify([]byte(q.Encode()))
	if err != nil {
		t.Fatalf("verifyNotify 失败: %v", err)
	}
	if !notif.Paid {
		t.Fatal("Paid 应为 true")
	}
	if notif.OutTradeNo != "TP20261214001" {
		t.Fatalf("OutTradeNo 不符: %s", notif.OutTradeNo)
	}
	if notif.TradeNo != "2026121422001" {
		t.Fatalf("TradeNo 不符: %s", notif.TradeNo)
	}
	if notif.Amount != 12.34 {
		t.Fatalf("Amount 不符: %v", notif.Amount)
	}
}

// TestEZFPVerifyNotify_NotSuccess 验证非 TRADE_SUCCESS 状态被拒绝。
func TestEZFPVerifyNotify_NotSuccess(t *testing.T) {
	privPEM, pubPEM := genTestKeyPair(t)
	params := map[string]string{
		"out_trade_no": "TP1",
		"money":        "1.00",
		"trade_status": "WAIT_BUYER_PAY",
	}
	sign, _ := ezfpSign(params, privPEM)
	params["sign"] = sign
	q := url.Values{}
	for k, v := range params {
		q.Set(k, v)
	}
	client := &ezfpClient{cfg: &ezfpConfig{PlatformPublicKey: pubPEM}}
	if _, err := client.verifyNotify([]byte(q.Encode())); err == nil {
		t.Fatal("非成功状态应报错")
	}
}

// TestEZFPVerifyNotify_BadSign 验证伪造签名被拒绝。
func TestEZFPVerifyNotify_BadSign(t *testing.T) {
	_, pubPEM := genTestKeyPair(t)
	q := url.Values{}
	q.Set("out_trade_no", "TP1")
	q.Set("money", "1.00")
	q.Set("trade_status", "TRADE_SUCCESS")
	q.Set("sign", base64.StdEncoding.EncodeToString([]byte("forged-signature-bytes")))
	client := &ezfpClient{cfg: &ezfpConfig{PlatformPublicKey: pubPEM}}
	if _, err := client.verifyNotify([]byte(q.Encode())); err == nil {
		t.Fatal("伪造签名应报错")
	}
}
