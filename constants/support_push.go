package constants

// Push dispatch statuses. Only "sent" and "collapsed" are terminal-delivered states; "failed" is
// retried by the sweeper until the attempt cap is reached.
const (
	PushStatusPending   = "pending"
	PushStatusSent      = "sent"
	PushStatusFailed    = "failed"
	PushStatusCollapsed = "collapsed"
)

// Push platforms accepted by the token registration endpoint.
const (
	PushPlatformIOS     = "ios"
	PushPlatformAndroid = "android"
	PushPlatformWeb     = "web"
)

const PushChannelFCM = "fcm"
const SupportSettingPushEnabled = "support.push_enabled"
const SupportPushCollapseKeyPrefix = "support:push:collapse:"

const (
	SupportRateLimitPushTokenRegister = "push-token-register"
	SupportRateLimitPushTokenRevoke   = "push-token-revoke"
)

const SupportPushNotificationEventType = "support.chat.message"
const SupportPushNotificationSSEEvent = "notification.created"
const SupportRateLimitNotificationStream = "notification-stream"
