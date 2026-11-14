// Package mail 提供兼容隐式 TLS 和 STARTTLS 的邮件发送工具。
package mail

import (
	"crypto/tls"
	"hotgo/internal/model"
	"hotgo/utility/validate"
	"net"
	"net/smtp"
	"strings"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
)

// Send 保持原邮件配置、分号分隔收件人与 HTML 邮件格式兼容。
func Send(config *model.EmailConfig, to, subject, body string) error {
	if config == nil {
		return gerror.New("邮件配置不能为空")
	}
	if to == "" {
		return gerror.New("收件人不能为空")
	}
	recipients := strings.Split(to, ";")
	for _, recipient := range recipients {
		if !validate.IsEmail(recipient) {
			return gerror.Newf("邮件格式不正确，请检查：%v", recipient)
		}
	}
	msg := []byte("To: " + to + "\r\nFrom: " + config.SendName + "<" + config.User + ">\r\nSubject: " + subject + "\r\nContent-Type: text/html; charset=UTF-8\r\n\r\n" + body)
	auth := smtp.PlainAuth("", config.User, config.Password, config.Host)
	return SendMail(config.Addr, auth, config.User, recipients, msg)
}

// SendMail 使用与 smtp.SendMail 相同的参数，额外支持 465 端口隐式 TLS。
// 其他端口仅在服务声明 STARTTLS 时升级；升级失败不会降级重试。
func SendMail(addr string, auth smtp.Auth, from string, to []string, msg []byte) error {
	return sendMail(addr, auth, from, to, msg, nil)
}

// tlsConfig 仅供包内测试注入本地证书信任；生产入口始终使用系统信任库。
func sendMail(addr string, auth smtp.Auth, from string, to []string, msg []byte, tlsConfig *tls.Config) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return gerror.Wrap(err, "解析 SMTP 地址失败")
	}
	config := &tls.Config{}
	if tlsConfig != nil {
		config = tlsConfig.Clone()
	}
	config.ServerName = host
	config.MinVersion = tls.VersionTLS12
	config.InsecureSkipVerify = false
	deadline := time.Now().Add(30 * time.Second)
	dialer := &net.Dialer{Timeout: 10 * time.Second, Deadline: deadline}
	var conn net.Conn
	if port == "465" {
		conn, err = tls.DialWithDialer(dialer, "tcp", addr, config)
		if err != nil {
			return gerror.Wrap(err, "连接 SMTP 或 TLS 握手失败")
		}
	} else {
		conn, err = dialer.Dial("tcp", addr)
		if err != nil {
			return gerror.Wrap(err, "连接 SMTP 失败")
		}
	}
	defer conn.Close()
	if err = conn.SetDeadline(deadline); err != nil {
		return gerror.Wrap(err, "设置 SMTP 会话超时失败")
	}
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return gerror.Wrap(err, "读取 SMTP 欢迎消息失败")
	}
	defer client.Close()
	if err = client.Hello("localhost"); err != nil {
		return gerror.Wrap(err, "SMTP 问候失败")
	}
	if port != "465" {
		if ok, _ := client.Extension("STARTTLS"); ok {
			if err = client.StartTLS(config); err != nil {
				return gerror.Wrap(err, "SMTP STARTTLS 握手失败")
			}
		}
	}
	if auth != nil {
		if ok, _ := client.Extension("AUTH"); !ok {
			return gerror.New("SMTP 认证失败：服务未声明 AUTH 支持")
		}
		if err = client.Auth(auth); err != nil {
			return gerror.Wrap(err, "SMTP 认证失败")
		}
	}
	if err = client.Mail(from); err != nil {
		return gerror.Wrap(err, "设置 SMTP 发件人失败")
	}
	for _, recipient := range to {
		if err = client.Rcpt(recipient); err != nil {
			return gerror.Wrap(err, "设置 SMTP 收件人失败")
		}
	}
	writer, err := client.Data()
	if err != nil {
		return gerror.Wrap(err, "开启 SMTP DATA 失败")
	}
	if _, err = writer.Write(msg); err != nil {
		return gerror.Wrap(err, "写入 SMTP DATA 失败")
	}
	if err = writer.Close(); err != nil {
		return gerror.Wrap(err, "提交 SMTP DATA 失败")
	}
	if err = client.Quit(); err != nil {
		return gerror.Wrap(err, "结束 SMTP 会话失败")
	}
	return nil
}
