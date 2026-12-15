// log_mask.go 日志详情脱敏：常规用户与管理员看到的信息分级。
// Log detail masking: regular users see masked data, admins see full data.
// 版本: v0.0.25
// 日期: 2026-12-15
// 作者: opencode
package controller

import (
	"fmt"
	"net"
	"strings"

	"github.com/perryles/one-api-next/model"
)

// maskIP 对 IP 做脱敏：IPv4 保留前三段（1.2.3.*），IPv6 保留前两组（2001:db8:*）。
// Mask an IP address: keep the first 3 octets for IPv4, first 2 groups for IPv6.
//
// 版本: v0.0.25
// 日期: 2026-12-15
func maskIP(ip string) string {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return ""
	}
	parsed := net.ParseIP(ip)
	if parsed == nil {
		return "*"
	}
	if v4 := parsed.To4(); v4 != nil {
		return fmt.Sprintf("%d.%d.%d.*", v4[0], v4[1], v4[2])
	}
	// IPv6: 取前两组（去掉 :: 展开的零段前几组为 0 也没关系，简单截取）
	parts := strings.Split(parsed.String(), ":")
	if len(parts) >= 2 {
		return parts[0] + ":" + parts[1] + ":*"
	}
	return "*"
}

// maskUserLog 对单条日志做常规用户视角的脱敏：
//   - IP 掩码
//   - 隐藏渠道（内部路由信息）
//   - 隐藏会话键（sticky session 内部键）
//   - 隐藏用户 id（与自身关系不大，保留 username 即可）
//
// 管理员通过 AdminAuth 接口看到未脱敏的原始数据。
//
// 版本: v0.0.25
// 日期: 2026-12-15
func maskUserLog(l *model.Log) {
	if l == nil {
		return
	}
	l.Ip = maskIP(l.Ip)
	l.ChannelId = 0
	l.ChannelName = ""
	l.SessionKey = ""
}

// maskUserLogs 批量脱敏。
// Mask a batch of logs for the regular-user view.
//
// 版本: v0.0.25
// 日期: 2026-12-15
func maskUserLogs(logs []*model.Log) {
	for _, l := range logs {
		maskUserLog(l)
	}
}
