package system

import (
	"github.com/mo7amed4522/tayara_api/global"
)

// SysAccountAuditRecord is the append-only audit trail for account mutations
// (PH1-10: system-admin registration). It is deliberately NOT sys_operation_record:
// that table is a per-request HTTP log (method/path/body/status/latency) written by
// middleware.OperationRecord, has no action/target/outcome vocabulary, and stores the
// raw request body — which for a registration is the plaintext password. This table
// records one row per attempt, success or failure, and is written by the service that
// owns the operation.
//
// It never stores a credential: ActorKeyHash is a truncated SHA-256 of the presented
// super-admin key, used only to correlate attempts made with the same key.
type SysAccountAuditRecord struct {
	ID            uint   `json:"id" gorm:"primarykey;comment:Row id"`
	Actor         string `json:"actor" gorm:"column:actor;size:64;index;comment:Actor: synthetic principal, e.g. system:super-admin-key"`
	ActorKeyHash  string `json:"actorKeyHash" gorm:"column:actor_key_hash;size:64;comment:SHA-256 (first 16 hex) of the presented key. A HASH, never the key"`
	TargetType    string `json:"targetType" gorm:"column:target_type;size:32;comment:Principal type of the mutated account"`
	TargetID      uint   `json:"targetId" gorm:"column:target_id;comment:Id of the mutated account; 0 when no account exists"`
	Action        string `json:"action" gorm:"column:action;size:64;index;comment:Action, e.g. admin.registration.create"`
	Outcome       string `json:"outcome" gorm:"column:outcome;size:16;comment:success|failure"`
	FailureReason string `json:"failureReason" gorm:"column:failure_reason;size:32;comment:rate_limited|invalid_super_admin_key|validation_failed|db_error|(empty)"`
	RequestIP     string `json:"requestIp" gorm:"column:request_ip;size:64;comment:Client ip"`
	RequestID     string `json:"requestId" gorm:"column:request_id;size:64;comment:Request correlation id; empty when the request carries none"`
	global.GVA_MODEL
}

func (SysAccountAuditRecord) TableName() string { return "sys_account_audit" }
