package notification

import (
	"context"
	"strconv"
	"strings"
	"time"

	appports "xiaoheiplay/internal/app/ports"
	appshared "xiaoheiplay/internal/app/shared"
	"xiaoheiplay/internal/domain"
)

type reminderRepository interface {
	ListUpcomingReminders(ctx context.Context, now, before time.Time) ([]domain.VPSInstance, error)
	ClaimExpiryReminder(ctx context.Context, id, userID int64, expiry, now time.Time) (bool, error)
}

type messageCenter interface {
	NotifyUser(ctx context.Context, userID int64, typ, title, content string) error
}

type Service struct {
	settings appports.SettingsRepository
	vps      reminderRepository
	users    appports.UserRepository
	email    appports.EmailSender
	messages messageCenter
}

func NewService(
	settings appports.SettingsRepository,
	vps reminderRepository,
	users appports.UserRepository,
	email appports.EmailSender,
	messages messageCenter,
) *Service {
	return &Service{
		settings: settings,
		vps:      vps,
		users:    users,
		email:    email,
		messages: messages,
	}
}

func (s *Service) SendExpireReminders(ctx context.Context) error {
	if s.email == nil {
		return nil
	}
	enabled, err := s.settings.GetSetting(ctx, "email_expire_enabled")
	if err != nil {
		return err
	}
	if !strings.EqualFold(enabled.ValueJSON, "true") {
		return nil
	}
	for _, key := range []string{"email_enabled", "smtp_enabled"} {
		setting, err := s.settings.GetSetting(ctx, key)
		if err != nil {
			return err
		}
		if strings.EqualFold(setting.ValueJSON, "false") {
			return nil
		}
	}
	daysSetting, err := s.settings.GetSetting(ctx, "expire_reminder_days")
	if err != nil {
		return err
	}
	days, err := strconv.Atoi(daysSetting.ValueJSON)
	if err != nil {
		return err
	}
	if days <= 0 {
		return nil
	}
	now := time.Now()
	before := now.AddDate(0, 0, days)
	instances, err := s.vps.ListUpcomingReminders(ctx, now, before)
	if err != nil || len(instances) == 0 {
		return err
	}
	templates, err := s.settings.ListEmailTemplates(ctx)
	if err != nil {
		return err
	}
	var reminder domain.EmailTemplate
	for _, tmpl := range templates {
		if tmpl.Name == "expire_reminder" {
			reminder = tmpl
			break
		}
	}
	if !reminder.Enabled {
		return nil
	}
	siteName := appshared.MailSiteName(ctx, s.settings)
	var sendErr error
	for _, inst := range instances {
		if inst.ExpireAt == nil || !inst.ExpireAt.After(time.Now()) || inst.ExpireAt.After(before) {
			continue
		}
		user, userErr := s.users.GetUserByID(ctx, inst.UserID)
		if userErr != nil || strings.TrimSpace(user.Email) == "" {
			continue
		}
		data := map[string]any{
			"site_name": siteName,
			"user": map[string]any{
				"id":       user.ID,
				"username": user.Username,
				"email":    user.Email,
				"qq":       user.QQ,
			},
			"vps": map[string]any{
				"name":      inst.Name,
				"expire_at": inst.ExpireAt.Format("2006-01-02 15:04:05"),
			},
		}
		renderedSubject := appshared.RenderTemplate(reminder.Subject, data, false)
		renderedBody := appshared.RenderTemplate(reminder.Body, data, appshared.IsHTMLContent(reminder.Body))
		claimed, err := s.vps.ClaimExpiryReminder(ctx, inst.ID, user.ID, *inst.ExpireAt, time.Now())
		if err != nil {
			return err
		}
		if !claimed {
			continue
		}
		if err := s.email.Send(ctx, user.Email, renderedSubject, renderedBody); err != nil {
			sendErr = domain.ErrEmailSendFailed
		}
		if s.messages != nil {
			_ = s.messages.NotifyUser(ctx, user.ID, "expire", "云服务器即将到期", "云服务器「"+inst.Name+"」将于 "+inst.ExpireAt.Format("2006-01-02 15:04:05")+" 到期，请及时续费。")
		}
	}
	return sendErr
}
