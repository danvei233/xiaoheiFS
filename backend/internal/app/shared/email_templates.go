package shared

import (
	"context"
	"strings"

	"xiaoheiplay/internal/domain"
)

func MailSiteName(ctx context.Context, settings interface {
	GetSetting(context.Context, string) (domain.Setting, error)
}) string {
	if item, err := settings.GetSetting(ctx, "site_name"); err == nil && strings.TrimSpace(item.ValueJSON) != "" {
		return strings.TrimSpace(item.ValueJSON)
	}
	return "云控制台"
}

// DefaultEmailTemplates is shared by install, upgrade and the admin template picker.
// Inline styles and presentation tables work in clients that strip style blocks.
func DefaultEmailTemplates() []domain.EmailTemplate {
	const header = `<div lang="zh-CN" style="background:#f2f5fa;padding:24px 10px;font:15px/1.75 'PingFang SC','Microsoft YaHei',Arial,sans-serif;color:#263954">
<table role="presentation" width="100%" cellspacing="0" cellpadding="0" align="center" style="max-width:600px;margin:0 auto;background:#fff;border-collapse:collapse">
<tr><td style="background:#162744;border-top:4px solid #1475ff;padding:17px 24px">
<table role="presentation" width="100%" cellspacing="0" cellpadding="0"><tr>
<td style="font-size:20px;font-weight:700;color:#fff">{{.site_name}}</td>
<td align="right" style="color:#b8d8ff;font-size:13px">`
	const footer = `</td></tr>
<tr><td style="padding:16px 24px;border-top:1px solid #e5ebf3;font-size:13px;line-height:1.8;color:#687992">此邮件由 {{.site_name}} 自动发送，请勿直接回复。<br>如需帮助，请登录控制台提交工单。</td></tr>
</table></div>`
	field := func(label, value string) string {
		return `<div style="padding:5px 0"><div style="color:#586c88;font-size:13px">` + label + `</div><strong style="font-size:16px;word-break:break-all">` + value + `</strong></div>`
	}
	code := `<div style="font:bold 28px/1.5 Consolas,monospace;letter-spacing:4px;color:#0052d9;word-break:break-all">{{.code}}</div>`
	makeMail := func(name, category, title, intro, details, action string) domain.EmailTemplate {
		body := header + category + `</td></tr></table></td></tr>
<tr><td style="padding:28px 24px">
<h1 style="margin:0 0 14px;font-size:22px;line-height:1.45;color:#14233d">` + title + `</h1>
<p style="margin:0 0 18px">` + intro + `</p>
<div style="background:#f1f6ff;border-left:3px solid #0052d9;padding:11px 18px;margin-bottom:18px">` + details + `</div>
<p style="margin:0">` + action + `</p>` + footer
		return domain.EmailTemplate{Name: name, Subject: "【{{.site_name}}】" + title, Body: body, Enabled: true}
	}
	order := field("订单号", "{{.order.no}}")
	const safety = "请勿向任何人透露验证码，包括客服人员。如非本人操作，请忽略此邮件。"
	const alert = "如非本人操作，请立即登录官网修改密码，并联系支持人员检查账号安全。"
	return []domain.EmailTemplate{
		makeMail("provision_success", "云服务器", "云服务器已开通", "{{.user.username}}，您好！您的云服务器已就绪。", order, "请登录控制台，进入「云服务器」查看实例和连接信息。"),
		makeMail("expire_reminder", "云服务器", "云服务器即将到期", "{{.user.username}}，您好！以下实例即将到期，如需继续使用，请提前续费。", field("实例名称", "{{.vps.name}}")+field("到期时间", "{{.vps.expire_at}}"), "请登录控制台，进入「云服务器」，选择对应实例并点击「续费」。如已续费，请以控制台显示的到期时间为准。"),
		makeMail("order_approved", "订单管理", "订单已通过审核", "{{.user.username}}，您好！您的订单已通过审核。", order, "请在控制台的「订单管理」中查看处理进度。"),
		makeMail("order_rejected", "订单管理", "订单未通过审核", "{{.user.username}}，您好！以下订单未通过审核。", order, "请在控制台的「订单管理」中查看订单详情。如有疑问，请在工单中附上订单号。"),
		makeMail("password_reset", "账号安全", "重置管理员密码", "{{.user.username}}，您好！请在重置页面输入以下令牌。", field("重置令牌", "{{.token}}"), "请妥善保管令牌，切勿转发。如非本人操作，请忽略此邮件。"),
		makeMail("register_verify_code", "账号安全", "注册验证码", "请在注册页面输入以下验证码，完成邮箱验证。", code, safety),
		makeMail("login_ip_change_alert", "账号安全", "账号登录提醒", "您的账号有一次新的登录，请核对以下信息。", field("登录时间", "{{.time}}")+field("登录地点", "{{.city}}")+field("IP 地址", "{{.ip}}"), alert),
		makeMail("password_reset_verify_code", "账号安全", "找回密码验证码", "您正在重置账号密码，请在找回密码页面输入以下验证码。", code, safety),
		makeMail("email_bind_verify_code", "账号安全", "绑定邮箱验证码", "您正在绑定登录邮箱，请在邮箱验证页面输入以下验证码。", code, safety),
		makeMail("email_change_alert_old_contact", "账号安全", "登录邮箱已变更", "您的登录邮箱已变更，请核对以下信息。", field("变更时间", "{{.time}}")+field("原邮箱", "{{.old_email}}")+field("新邮箱", "{{.new_email}}"), alert),
	}
}
