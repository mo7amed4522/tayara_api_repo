package engage

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/mo7amed4522/tayara_api/constants"
	"github.com/mo7amed4522/tayara_api/global"
	"github.com/mo7amed4522/tayara_api/model/engage"
	engageReq "github.com/mo7amed4522/tayara_api/model/engage/request"
	"github.com/mo7amed4522/tayara_api/service/engage/dispatch"
	"github.com/mo7amed4522/tayara_api/utils"
	"go.uber.org/zap"
	"gorm.io/gorm/clause"
)

// NotificationServices records and delivers notifications. Templates drive the message body; the
// provider dispatchers (SMTP email / FCM push) do the actual delivery and mark sent/failed.
type NotificationServices struct{}

var errNotificationDeliveryDeferred = errors.New("notification delivery deferred")

// Emit records a notification for a recipient, then attempts provider delivery. If a template
// exists for (event_type, channel) it replaces the title/body. Delivery is best-effort: a send
// failure marks the record failed but never fails the calling flow.
func (n NotificationServices) Emit(eventType, recipientType string, recipientID uint, channel, title, body string) {
	n.emit(eventType, recipientType, recipientID, channel, title, body, "", true)
}

// EmitWithImage persists the notification, including its image URL, before attempting delivery.
func (n NotificationServices) EmitWithImage(eventType, recipientType string, recipientID uint, channel, title, body, imageURL string) {
	n.emit(eventType, recipientType, recipientID, channel, title, body, imageURL, false)
}

func (n NotificationServices) emit(eventType, recipientType string, recipientID uint, channel, title, body, imageURL string, useTemplate bool) {
	if global.GVA_DB == nil {
		global.GVA_LOG.Info("notify (db not init)", zap.String("event", eventType))
		return
	}
	// prefer the configured template
	if useTemplate {
		var tpl engage.NotificationTemplate
		if err := global.GVA_DB.Where("event_type = ? AND channel = ? AND is_active = ?", eventType, channel, true).
			First(&tpl).Error; err == nil {
			if tpl.Subject != "" {
				title = tpl.Subject
			}
			if tpl.Body != "" {
				body = tpl.Body
			}
		}
	}
	rec := &engage.Notification{
		NotificationCode: utils.NextCode(constants.CodePrefixNotification),
		EventType:        eventType,
		RecipientType:    recipientType,
		RecipientID:      recipientID,
		Channel:          channel,
		Status:           constants.NotificationStatusPending,
		Title:            title,
		Body:             body,
		ImageURL:         imageURL,
	}
	if err := global.GVA_DB.Create(rec).Error; err != nil {
		global.GVA_LOG.Error("failed to emit notification", zap.Error(err))
		return
	}
	// deliver via the provider dispatcher
	if err := n.deliver(rec); err != nil {
		if errors.Is(err, errNotificationDeliveryDeferred) {
			return
		}
		_ = global.GVA_DB.Model(&engage.Notification{}).Where("id = ?", rec.ID).
			Update("status", constants.NotificationStatusFailed).Error
		return
	}
	_ = global.GVA_DB.Model(&engage.Notification{}).Where("id = ?", rec.ID).
		Update("status", constants.NotificationStatusSent).Error
}

// deliver routes a notification to the SMTP (email) or FCM (push) dispatcher.
func (n NotificationServices) deliver(rec *engage.Notification) error {
	ctx := context.Background()
	switch rec.Channel {
	case constants.NotifChannelEmail:
		var smtp dispatch.SmtpSender
		if !smtp.Enabled() {
			return nil // not configured -> treat as sent (no provider)
		}
		return smtp.Send([]string{recipientEmail(rec)}, rec.Title, rec.Body)
	case constants.NotifChannelPush:
		var fcm dispatch.FcmSender
		if !fcm.Enabled() {
			return errNotificationDeliveryDeferred
		}
		tokens, err := n.deviceTokens(rec.RecipientID)
		if err != nil {
			return err
		}
		if len(tokens) == 0 {
			return errNotificationDeliveryDeferred
		}
		return fcm.Send(ctx, tokens, rec.Title, rec.Body, rec.ImageURL)
	default:
		return nil
	}
}

// deviceTokens returns the recipient's active FCM tokens (push delivery targets).
func (n NotificationServices) deviceTokens(userID uint) ([]string, error) {
	var rows []engage.DeviceToken
	if err := global.GVA_DB.Where("user_id = ? AND is_active = ?", userID, true).Find(&rows).Error; err != nil {
		return nil, err
	}

	var pushTokens []engage.PushToken
	if err := global.GVA_DB.Where("user_id = ? AND is_active = ?", userID, true).Find(&pushTokens).Error; err != nil {
		return nil, err
	}

	out := make([]string, 0, len(rows)+len(pushTokens))
	seen := make(map[string]struct{}, len(rows)+len(pushTokens))
	for _, r := range rows {
		if _, exists := seen[r.Token]; exists {
			continue
		}
		seen[r.Token] = struct{}{}
		out = append(out, r.Token)
	}
	for _, r := range pushTokens {
		if _, exists := seen[r.Token]; exists {
			continue
		}
		seen[r.Token] = struct{}{}
		out = append(out, r.Token)
	}
	return out, nil
}

// Render applies the active admin template for (eventType, channel) to a generated title/body. A
// template may reference the generated values with {{title}} and {{body}}, so a wrapper such as
// "Support: {{title}}" keeps the chat preview. A missing template or an empty field keeps the
// caller's value.
func (n NotificationServices) Render(eventType, channel, title, body string) (string, string) {
	if global.GVA_DB == nil {
		return title, body
	}
	var tpl engage.NotificationTemplate
	if err := global.GVA_DB.Where("event_type = ? AND channel = ? AND is_active = ?", eventType, channel, true).
		First(&tpl).Error; err != nil {
		return title, body
	}
	generatedTitle, generatedBody := title, body
	if tpl.Subject != "" {
		title = expandNotificationTemplate(tpl.Subject, generatedTitle, generatedBody)
	}
	if tpl.Body != "" {
		body = expandNotificationTemplate(tpl.Body, generatedTitle, generatedBody)
	}
	return title, body
}

// Record persists a notification without delivering it, for callers that own delivery. The code is
// the idempotency key: when a row with that code already exists nothing is written and created is
// false. The caller marks the delivery outcome with SetStatusByCode.
func (n NotificationServices) Record(code, eventType, recipientType string, recipientID uint, channel, title, body, imageURL string) (uint, bool, error) {
	if global.GVA_DB == nil {
		return 0, false, errors.New("db not init")
	}
	if code == "" {
		code = utils.NextCode(constants.CodePrefixNotification)
	}
	rec := &engage.Notification{
		NotificationCode: code,
		EventType:        eventType,
		RecipientType:    recipientType,
		RecipientID:      recipientID,
		Channel:          channel,
		Status:           constants.NotificationStatusPending,
		Title:            title,
		Body:             body,
		ImageURL:         imageURL,
	}
	res := global.GVA_DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "notification_code"}},
		DoNothing: true,
	}).Create(rec)
	if res.Error != nil {
		return 0, false, res.Error
	}
	if res.RowsAffected == 0 {
		var existing engage.Notification
		_ = global.GVA_DB.Select("id").Where("notification_code = ?", code).First(&existing).Error
		return existing.ID, false, nil
	}
	return rec.ID, true, nil
}

// SetStatusByCode updates a recorded notification's delivery status. A failure never overwrites a
// notification that another device token already delivered.
func (n NotificationServices) SetStatusByCode(code, status string) {
	if global.GVA_DB == nil || code == "" || status == "" {
		return
	}
	q := global.GVA_DB.Model(&engage.Notification{}).Where("notification_code = ?", code)
	if status == constants.NotificationStatusFailed {
		q = q.Where("status = ?", constants.NotificationStatusPending)
	}
	_ = q.Update("status", status).Error
}

func expandNotificationTemplate(s, title, body string) string {
	s = strings.ReplaceAll(s, "{{title}}", title)
	return strings.ReplaceAll(s, "{{body}}", body)
}

// recipientEmail resolves a recipient's email address. For email delivery the recipient id is a
// user id; we resolve it from the bx user profile. If none found, delivery is skipped.
func recipientEmail(rec *engage.Notification) string {
	var profile struct {
		Email string
	}
	_ = global.GVA_DB.Table("bx_user_profile").Select("email").Where("id = ?", rec.RecipientID).Scan(&profile).Error
	return profile.Email
}

// NotificationMaxDeliveryAttempts is the attempt cap for the retry sweep: after this many failed
// deliveries the row is marked failed and left for an admin instead of being retried forever.
const NotificationMaxDeliveryAttempts = 5

// RetryPending is the cron entry point for notification delivery: it re-attempts rows still
// pending (including rows whose inline delivery was deferred because FCM/push was unavailable).
// Rows on a channel whose provider is disabled are skipped and stay pending — no attempt is
// burned, so enabling the provider later lets the backlog drain. Returns the delivered count.
func (n NotificationServices) RetryPending() (int, error) {
	if global.GVA_DB == nil {
		return 0, errors.New("db not init")
	}
	cutoff := time.Now().Add(-time.Minute) // give the inline emitter a chance first
	var rows []engage.Notification
	if err := global.GVA_DB.Where("status = ? AND attempts < ? AND created_at <= ?",
		constants.NotificationStatusPending, NotificationMaxDeliveryAttempts, cutoff).
		Order("id asc").Limit(200).Find(&rows).Error; err != nil {
		return 0, err
	}
	delivered := 0
	for i := range rows {
		rec := &rows[i]
		if !channelEnabled(rec.Channel) {
			continue // provider disabled: skip without burning an attempt
		}
		err := n.deliver(rec)
		attempts := rec.Attempts + 1
		updates := map[string]interface{}{"attempts": attempts}
		switch {
		case err == nil:
			updates["status"] = constants.NotificationStatusSent
			delivered++
		case errors.Is(err, errNotificationDeliveryDeferred):
			continue // nothing attempted; leave it pending
		case attempts >= NotificationMaxDeliveryAttempts:
			updates["status"] = constants.NotificationStatusFailed
		}
		_ = global.GVA_DB.Model(&engage.Notification{}).Where("id = ?", rec.ID).Updates(updates).Error
	}
	return delivered, nil
}

// DeliverByID delivers a recorded (pending) notification and records the outcome. Used by jobs
// that persist the row first (idempotent Record) and then hand delivery to this sweep path.
func (n NotificationServices) DeliverByID(id uint) error {
	if global.GVA_DB == nil {
		return errors.New("db not init")
	}
	var rec engage.Notification
	if err := global.GVA_DB.First(&rec, id).Error; err != nil {
		return errors.New("notification not found")
	}
	if !channelEnabled(rec.Channel) {
		return nil
	}
	err := n.deliver(&rec)
	attempts := rec.Attempts + 1
	updates := map[string]interface{}{"attempts": attempts}
	if err == nil && !errors.Is(err, errNotificationDeliveryDeferred) {
		updates["status"] = constants.NotificationStatusSent
	} else if err != nil && !errors.Is(err, errNotificationDeliveryDeferred) && attempts >= NotificationMaxDeliveryAttempts {
		updates["status"] = constants.NotificationStatusFailed
	}
	_ = global.GVA_DB.Model(&engage.Notification{}).Where("id = ?", rec.ID).Updates(updates).Error
	return err
}

// channelEnabled reports whether the provider for a channel is configured on this deployment.
func channelEnabled(channel string) bool {
	switch channel {
	case constants.NotifChannelEmail:
		return (dispatch.SmtpSender{}).Enabled()
	case constants.NotifChannelPush:
		return (dispatch.FcmSender{}).Enabled()
	default:
		return true
	}
}

// Resend re-emits an existing notification by id (marks it pending/sent again).
func (n NotificationServices) Resend(id uint) (*engage.Notification, error) {
	if global.GVA_DB == nil {
		return nil, errors.New("db not init")
	}
	var rec engage.Notification
	if err := global.GVA_DB.First(&rec, id).Error; err != nil {
		return nil, errors.New("notification not found")
	}
	if err := global.GVA_DB.Model(&engage.Notification{}).Where("id = ?", id).
		Update("status", constants.NotificationStatusPending).Error; err != nil {
		return nil, err
	}
	rec.Status = constants.NotificationStatusPending
	return &rec, nil
}

// ListNotifications returns notifications filtered by recipient/status for the
// caller's scope (admin sees all; a scoped principal sees only its own rows).
// An unscoped call is refused: there is no "0 means everything" fallback.
func (n NotificationServices) ListNotifications(req engageReq.NotificationPageReq, recipientType string, scope utils.Scope) ([]engage.Notification, int64, int64, error) {
	if err := scope.Check("engage.ListNotifications"); err != nil {
		return nil, 0, 0, err
	}
	if global.GVA_DB == nil {
		return nil, 0, 0, errors.New("db not init")
	}
	db := global.GVA_DB.Model(&engage.Notification{})
	if recipientType != "" {
		db = db.Where("recipient_type = ?", recipientType)
	}
	switch scope.Kind {
	case utils.ScopeAll:
		// admin-level: no recipient filter
	case utils.ScopeCustomer, utils.ScopeAgent, utils.ScopeSelf:
		db = db.Where("recipient_id = ?", scope.ID)
	default:
		return nil, 0, 0, utils.ErrUnscopedRead
	}
	if req.Status != "" {
		db = db.Where("status = ?", req.Status)
	}
	var list []engage.Notification
	pr, err := utils.PaginateWithCustomQuery(db, db.Order("created_at desc"), req.Page, req.PageSize, &list)
	if err != nil {
		return nil, 0, 0, err
	}
	return list, pr.Total, pr.TotalPage, nil
}

// --- notification templates ---

// UpsertTemplate creates or updates a notification template (keyed by event_type + channel).
func (n NotificationServices) UpsertTemplate(req engageReq.NotificationTemplateReq) (*engage.NotificationTemplate, error) {
	if global.GVA_DB == nil {
		return nil, errors.New("db not init")
	}
	if req.ID > 0 {
		var exists engage.NotificationTemplate
		if err := global.GVA_DB.First(&exists, req.ID).Error; err != nil {
			return nil, errors.New("template not found")
		}
		err := global.GVA_DB.Model(&engage.NotificationTemplate{}).Where("id = ?", req.ID).Updates(map[string]interface{}{
			"event_type": req.EventType, "channel": req.Channel, "subject": req.Subject,
			"body": req.Body, "is_active": req.IsActive,
		}).Error
		if err != nil {
			return nil, err
		}
		exists.EventType, exists.Channel, exists.Subject, exists.Body, exists.IsActive =
			req.EventType, req.Channel, req.Subject, req.Body, req.IsActive
		return &exists, nil
	}
	tpl := &engage.NotificationTemplate{
		EventType: req.EventType, Channel: req.Channel, Subject: req.Subject, Body: req.Body, IsActive: req.IsActive,
	}
	if err := global.GVA_DB.Create(tpl).Error; err != nil {
		return nil, err
	}
	return tpl, nil
}

// DeleteTemplate removes a notification template.
func (n NotificationServices) DeleteTemplate(id uint) error {
	if global.GVA_DB == nil {
		return errors.New("db not init")
	}
	return global.GVA_DB.Delete(&engage.NotificationTemplate{}, id).Error
}

// ListTemplates returns a paginated list of notification templates.
func (n NotificationServices) ListTemplates(page, pageSize int) ([]engage.NotificationTemplate, int64, int64, error) {
	if global.GVA_DB == nil {
		return nil, 0, 0, errors.New("db not init")
	}
	var list []engage.NotificationTemplate
	countDB := global.GVA_DB.Model(&engage.NotificationTemplate{})
	queryDB := global.GVA_DB.Model(&engage.NotificationTemplate{}).
		Order("event_type asc, channel asc")
	pr, err := utils.PaginateWithCustomQuery(countDB, queryDB, page, pageSize, &list)
	if err != nil {
		return nil, 0, 0, err
	}
	return list, pr.Total, pr.TotalPage, nil
}
