// log_mask_test 日志脱敏（IP 掩码与常规用户视角字段清理）的单元测试。
// Unit tests for log masking (IP masking and regular-user field scrubbing).
// 版本: v0.0.25
// 日期: 2026-12-15
// 作者: opencode
package controller

import (
	"testing"

	"github.com/perryles/one-api-next/model"
)

// TestMaskIP 验证 IPv4 / IPv6 / 空值 / 非法值的掩码规则。
func TestMaskIP(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"192.168.1.100", "192.168.1.*"},
		{"10.0.0.5", "10.0.0.*"},
		{"8.8.8.8", "8.8.8.*"},
		{"", ""},
		{"not-an-ip", "*"},
		{"2001:db8::1", "2001:db8:*"},
	}
	for _, c := range cases {
		if got := maskIP(c.in); got != c.want {
			t.Errorf("maskIP(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	// IPv4-mapped IPv6 也应归一化为 IPv4 掩码
	if got := maskIP("::ffff:192.168.1.10"); got != "192.168.1.*" {
		t.Errorf("IPv4-mapped IPv6 mask = %q, want 192.168.1.*", got)
	}
}

// TestMaskUserLog 验证常规用户视角脱敏：IP 掩码 + 清空渠道/会话键，其余字段保留。
func TestMaskUserLog(t *testing.T) {
	l := &model.Log{
		Id:          1,
		UserId:      2,
		Username:    "alice",
		ModelName:   "Qwen/Qwen3.5-9B",
		Ip:          "203.0.113.9",
		ChannelId:   7,
		ChannelName: "HuggingFace Router",
		SessionKey:  "sess-abc",
		Quota:       123,
		Protocol:    "chat.completions",
		Group:       "default",
	}
	maskUserLog(l)
	if l.Ip != "203.0.113.*" {
		t.Fatalf("IP 未脱敏: %q", l.Ip)
	}
	if l.ChannelId != 0 || l.ChannelName != "" {
		t.Fatalf("渠道信息未清空: id=%d name=%q", l.ChannelId, l.ChannelName)
	}
	if l.SessionKey != "" {
		t.Fatalf("会话键未清空: %q", l.SessionKey)
	}
	// 非敏感字段保留
	if l.ModelName != "Qwen/Qwen3.5-9B" || l.Protocol != "chat.completions" || l.Group != "default" {
		t.Fatalf("模型/协议/分组不应被清空: %+v", l)
	}
	// nil 安全
	maskUserLog(nil)
	maskUserLogs(nil)
}
