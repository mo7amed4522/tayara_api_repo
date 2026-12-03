package task

import "gorm.io/gorm"

// Handlers maps every catalog task key (task/catalog) to its cron entry point. This is the single
// place the scheduler and the admin registry get the executable function from: a key that has no
// handler, or a handler that has no catalog entry, is a wiring bug caught by the build/registry.
func Handlers() map[string]func(*gorm.DB) error {
	return map[string]func(*gorm.DB) error{
		"booking_sla":            BookingSLATask,
		"hold_release":           HoldReleaseTask,
		"offer_expiry":           OfferExpiryTask,
		"support_presence":       SupportPresenceTask,
		"support_last_seen":      SupportLastSeenTask,
		"support_attachments":    SupportAttachmentTask,
		"support_outbox":         SupportOutboxTask,
		"support_push_retry":     SupportPushRetryTask,
		"recommendation_refresh": RecommendationRefreshTask,
		"ad_scheduler":           AdSchedulerTask,
		"doc_expiry_warning":     DocExpiryWarningTask,
		"payout_prepare":         PayoutPrepareTask,
		"payment_settlement":     PaymentSettlementTask,
		"notification_retry":     NotificationRetryTask,
		"refund_reconcile":       RefundReconcileTask,
		"bloom_rebuild":          BloomRebuildTask,
	}
}
