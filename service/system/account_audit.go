package system

import (
	"crypto/sha256"
	"encoding/hex"

	"github.com/mo7amed4522/tayara_api/global"
	"github.com/mo7amed4522/tayara_api/model/system"
	"go.uber.org/zap"
)

// PH1-10: the account-mutation audit pattern. One row per attempt, written by the layer
// that owns the operation (the service for validation/db/success outcomes, the route
// middleware for a rejected-by-rate-limit attempt, since the service never runs there).
const (
	// AccountAuditActorSuperAdminKey is the synthetic actor for the shared super-admin key.
	// The key itself is never stored; the row carries a truncated SHA-256 of it instead.
	AccountAuditActorSuperAdminKey = "system:super-admin-key"

	AccountAuditTargetSystemAdmin             = "system_admin"
	AccountAuditActionAdminRegistrationCreate = "admin.registration.create"

	AccountAuditOutcomeSuccess = "success"
	AccountAuditOutcomeFailure = "failure"

	AccountAuditReasonRateLimited = "rate_limited"
	AccountAuditReasonInvalidKey  = "invalid_super_admin_key"
	AccountAuditReasonValidation  = "validation_failed"
	AccountAuditReasonDBError     = "db_error"
)

// AccountAuditEvent is one audit row to append.
type AccountAuditEvent struct {
	Actor         string
	ActorKeyHash  string
	TargetType    string
	TargetID      uint
	Action        string
	Outcome       string
	FailureReason string
	RequestIP     string
	RequestID     string
}

type AccountAuditService struct{}

var AccountAuditServiceApp = new(AccountAuditService)

// Record appends the audit row. It is best effort by design: an audit write must never
// change the outcome of the operation it records (a created admin is not rolled back
// because the audit table is unavailable). Failures are logged, without the credential.
func (s *AccountAuditService) Record(ev AccountAuditEvent) {
	db := global.GVA_DB
	if db == nil {
		logAccountAuditFailure("account audit skipped: db not init", ev)
		return
	}
	row := system.SysAccountAuditRecord{
		Actor:         ev.Actor,
		ActorKeyHash:  ev.ActorKeyHash,
		TargetType:    ev.TargetType,
		TargetID:      ev.TargetID,
		Action:        ev.Action,
		Outcome:       ev.Outcome,
		FailureReason: ev.FailureReason,
		RequestIP:     ev.RequestIP,
		RequestID:     ev.RequestID,
	}
	if err := db.Create(&row).Error; err != nil {
		logAccountAuditFailure("account audit write failed", ev)
		if global.GVA_LOG != nil {
			global.GVA_LOG.Error("account audit write error", zap.Error(err))
		}
		return
	}
}

// logAccountAuditFailure records why a row was not written. It logs the action and the
// request ip only — never the presented credential and never its hash.
func logAccountAuditFailure(msg string, ev AccountAuditEvent) {
	if global.GVA_LOG == nil {
		return
	}
	global.GVA_LOG.Error(msg,
		zap.String("action", ev.Action),
		zap.String("outcome", ev.Outcome),
		zap.String("reason", ev.FailureReason),
		zap.String("ip", ev.RequestIP),
	)
}

// HashActorKey returns a correlation fingerprint for a shared secret: the first 16 hex
// characters of its SHA-256. This is a HASH — it is not reversible and it must never be
// treated as a credential. An absent key yields "" (nothing to correlate).
func HashActorKey(secret string) string {
	if secret == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])[:16]
}
