// email_test.go SMTP 认证机制自适应（PLAIN / LOGIN）单元测试。
// Unit tests for the SMTP auth-mechanism selection (PLAIN / LOGIN).
// 版本: v0.0.25
// 日期: 2026-12-14
// 作者: opencode
package message

import (
	"net/smtp"
	"testing"
)

// TestSMTPAutoAuth_PrefersPlain 验证服务端同时通告 PLAIN 与 LOGIN 时选 PLAIN。
func TestSMTPAutoAuth_PrefersPlain(t *testing.T) {
	a := &smtpAutoAuth{username: "u", password: "p", host: "smtp.example.com"}
	mech, resp, err := a.Start(&smtp.ServerInfo{
		Name: "smtp.example.com", TLS: true, Auth: []string{"LOGIN", "PLAIN"},
	})
	if err != nil {
		t.Fatalf("Start 不应报错: %v", err)
	}
	if mech != "PLAIN" {
		t.Fatalf("应选择 PLAIN，实际 %s", mech)
	}
	if string(resp) != "\x00u\x00p" {
		t.Fatalf("PLAIN 载荷不符: %q", resp)
	}
}

// TestSMTPAutoAuth_FallsBackToLogin 验证仅通告 LOGIN 时回退 LOGIN 并正确应答挑战。
// Dynadot 只提供 AUTH LOGIN，这正是原 smtp.PlainAuth 失败的场景。
func TestSMTPAutoAuth_FallsBackToLogin(t *testing.T) {
	a := &smtpAutoAuth{username: "hr@opcstart.cc", password: "secret", host: "webhost.dynadot.com"}
	mech, resp, err := a.Start(&smtp.ServerInfo{
		Name: "webhost.dynadot.com", TLS: true, Auth: []string{"LOGIN"},
	})
	if err != nil {
		t.Fatalf("Start 不应报错: %v", err)
	}
	if mech != "LOGIN" {
		t.Fatalf("应回退 LOGIN，实际 %s", mech)
	}
	if resp != nil {
		t.Fatalf("LOGIN 首包应为空，实际 %q", resp)
	}
	// 服务端依次下发 base64("Username:") / base64("Password:")，此处传明文挑战。
	got, err := a.Next([]byte("Username:"), true)
	if err != nil || string(got) != "hr@opcstart.cc" {
		t.Fatalf("用户名应答不符: got=%q err=%v", got, err)
	}
	got, err = a.Next([]byte("Password:"), true)
	if err != nil || string(got) != "secret" {
		t.Fatalf("密码应答不符: got=%q err=%v", got, err)
	}
	// more=false 表示认证结束。
	if _, err = a.Next(nil, false); err != nil {
		t.Fatalf("结束后不应报错: %v", err)
	}
}

// TestSMTPAutoAuth_NoUsableMechanism 验证无可用机制时报错而非静默失败。
func TestSMTPAutoAuth_NoUsableMechanism(t *testing.T) {
	a := &smtpAutoAuth{username: "u", password: "p", host: "smtp.example.com"}
	if _, _, err := a.Start(&smtp.ServerInfo{
		Name: "smtp.example.com", TLS: true, Auth: []string{"CRAM-MD5", "XOAUTH2"},
	}); err == nil {
		t.Fatal("无可用机制时应报错")
	}
}

// TestSMTPAutoAuth_RefusesPlaintext 验证非 TLS 且非本机时拒绝发送凭据。
func TestSMTPAutoAuth_RefusesPlaintext(t *testing.T) {
	a := &smtpAutoAuth{username: "u", password: "p", host: "smtp.example.com"}
	if _, _, err := a.Start(&smtp.ServerInfo{
		Name: "smtp.example.com", TLS: false, Auth: []string{"PLAIN"},
	}); err == nil {
		t.Fatal("明文连接应拒绝认证")
	}
	// 本机例外：允许明文认证（与 net/smtp 约定一致）。
	local := &smtpAutoAuth{username: "u", password: "p", host: "localhost"}
	if _, _, err := local.Start(&smtp.ServerInfo{
		Name: "localhost", TLS: false, Auth: []string{"PLAIN"},
	}); err != nil {
		t.Fatalf("本机应允许认证: %v", err)
	}
}

// TestSMTPAutoAuth_HostMismatch 验证主机名不匹配时拒绝（防凭据被投递到错误主机）。
func TestSMTPAutoAuth_HostMismatch(t *testing.T) {
	a := &smtpAutoAuth{username: "u", password: "p", host: "smtp.example.com"}
	if _, _, err := a.Start(&smtp.ServerInfo{
		Name: "evil.example.net", TLS: true, Auth: []string{"PLAIN"},
	}); err == nil {
		t.Fatal("主机名不匹配时应报错")
	}
}

// TestSMTPAutoAuth_UnexpectedChallenge 验证未知挑战被明确拒绝。
func TestSMTPAutoAuth_UnexpectedChallenge(t *testing.T) {
	a := &smtpAutoAuth{username: "u", password: "p", host: "h"}
	if _, err := a.Next([]byte("SomethingElse:"), true); err == nil {
		t.Fatal("未知挑战应报错")
	}
}
