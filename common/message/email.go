package message

import (
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"strings"
	"time"

	"github.com/perryles/one-api-next/common/config"
	"github.com/perryles/one-api-next/common/logger"
)

func shouldAuth() bool {
	return config.SMTPAccount != "" || config.SMTPToken != ""
}

// isLocalhost 与 net/smtp 内部判断保持一致：本地连接允许明文认证。
func isLocalhost(name string) bool {
	return name == "localhost" || name == "127.0.0.1" || name == "::1"
}

// smtpAutoAuth 按服务器通告的机制择优认证。
//
// 为什么不能直接用 smtp.PlainAuth：它会无条件发送 `AUTH PLAIN <base64>`，
// 完全不看服务端 EHLO 通告的机制。部分服务商（如 Dynadot）只提供
// `AUTH LOGIN`，收到 PLAIN 后回 334 挑战，PlainAuth.Next 随即返回
// "unexpected server challenge"，表现为验证码邮件发不出去。
// 这里优先用服务端通告的 PLAIN，否则回退到两段式 LOGIN 挑战应答。
//
// 版本: v0.0.25
// 日期: 2026-12-14
type smtpAutoAuth struct {
	username string
	password string
	host     string
}

// Start 依据 server.Auth 通告选择 PLAIN 或 LOGIN 机制。
func (a *smtpAutoAuth) Start(server *smtp.ServerInfo) (string, []byte, error) {
	// 明文连接下不发送凭据（与 net/smtp 的安全约定一致）。
	if !server.TLS && !isLocalhost(server.Name) {
		return "", nil, errors.New("unencrypted connection")
	}
	if server.Name != a.host {
		return "", nil, errors.New("wrong host name")
	}
	for _, m := range server.Auth {
		if strings.EqualFold(m, "PLAIN") {
			return "PLAIN", []byte("\x00" + a.username + "\x00" + a.password), nil
		}
	}
	for _, m := range server.Auth {
		if strings.EqualFold(m, "LOGIN") {
			return "LOGIN", nil, nil
		}
	}
	return "", nil, fmt.Errorf("服务器未提供可用的认证机制: %v", server.Auth)
}

// Next 回应 LOGIN 机制的用户名/密码挑战（base64 由 net/smtp 负责编码）。
func (a *smtpAutoAuth) Next(fromServer []byte, more bool) ([]byte, error) {
	if !more {
		return nil, nil
	}
	switch strings.ToLower(strings.TrimSpace(string(fromServer))) {
	case "username:":
		return []byte(a.username), nil
	case "password:":
		return []byte(a.password), nil
	}
	return nil, fmt.Errorf("unexpected server challenge: %s", fromServer)
}

// newSMTPAuth 构造按服务端机制自适应的认证器。
func newSMTPAuth() smtp.Auth {
	return &smtpAutoAuth{
		username: config.SMTPAccount,
		password: config.SMTPToken,
		host:     config.SMTPServer,
	}
}

func SendEmail(subject string, receiver string, content string) error {
	if receiver == "" {
		return fmt.Errorf("receiver is empty")
	}
	if config.SMTPFrom == "" { // for compatibility
		config.SMTPFrom = config.SMTPAccount
	}
	encodedSubject := fmt.Sprintf("=?UTF-8?B?%s?=", base64.StdEncoding.EncodeToString([]byte(subject)))

	// Extract domain from SMTPFrom
	parts := strings.Split(config.SMTPFrom, "@")
	var domain string
	if len(parts) > 1 {
		domain = parts[1]
	}
	// Generate a unique Message-ID
	buf := make([]byte, 16)
	_, err := rand.Read(buf)
	if err != nil {
		return err
	}
	messageId := fmt.Sprintf("<%x@%s>", buf, domain)

	mail := []byte(fmt.Sprintf("To: %s\r\n"+
		"From: %s<%s>\r\n"+
		"Subject: %s\r\n"+
		"Message-ID: %s\r\n"+ // add Message-ID header to avoid being treated as spam, RFC 5322
		"Date: %s\r\n"+
		"Content-Type: text/html; charset=UTF-8\r\n\r\n%s\r\n",
		receiver, config.SystemName, config.SMTPFrom, encodedSubject, messageId, time.Now().Format(time.RFC1123Z), content))

	auth := newSMTPAuth()
	addr := fmt.Sprintf("%s:%d", config.SMTPServer, config.SMTPPort)
	to := strings.Split(receiver, ";")

	if config.SMTPPort == 465 || !shouldAuth() {
		// need advanced client
		var conn net.Conn
		var err error
		if config.SMTPPort == 465 {
			// 465 为隐式 TLS：先建立 TLS 连接再发信。
			// 校验服务端证书，避免凭据被中间人截获（此前为 InsecureSkipVerify: true）。
			tlsConfig := &tls.Config{
				ServerName: config.SMTPServer,
			}
			conn, err = tls.Dial("tcp", fmt.Sprintf("%s:%d", config.SMTPServer, config.SMTPPort), tlsConfig)
		} else {
			conn, err = net.Dial("tcp", fmt.Sprintf("%s:%d", config.SMTPServer, config.SMTPPort))
		}
		if err != nil {
			return err
		}
		client, err := smtp.NewClient(conn, config.SMTPServer)
		if err != nil {
			return err
		}
		defer client.Close()
		if shouldAuth() {
			if err = client.Auth(auth); err != nil {
				return err
			}
		}
		if err = client.Mail(config.SMTPFrom); err != nil {
			return err
		}
		receiverEmails := strings.Split(receiver, ";")
		for _, receiver := range receiverEmails {
			if err = client.Rcpt(receiver); err != nil {
				return err
			}
		}
		w, err := client.Data()
		if err != nil {
			return err
		}
		_, err = w.Write(mail)
		if err != nil {
			return err
		}
		err = w.Close()
		if err != nil {
			return err
		}
		return nil
	}
	err = smtp.SendMail(addr, auth, config.SMTPAccount, to, mail)
	if err != nil && strings.Contains(err.Error(), "short response") { // 部分提供商返回该错误，但实际上邮件已经发送成功
		logger.SysWarnf("short response from SMTP server, return nil instead of error: %s", err.Error())
		return nil
	}
	return err
}
