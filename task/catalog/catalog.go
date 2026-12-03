// Package catalog is the single list of recurring background tasks: each task's stable key, its
// human name, its default cron spec and which feature gate it depends on.
//
// It is a leaf package (global/config only) so both the scheduler wiring in initialize/timer.go
// and the admin job registry in service/system can read it without an import cycle. Values are
// overridden by the `Timer.jobs:` block in config.yaml, which is therefore the single source of
// truth for cadence and enable/disable.
package catalog

import (
	"sync"
	"time"

	"github.com/mo7amed4522/tayara_api/global"
)

// Gate is a feature switch that can disable a task regardless of its `enabled` flag.
type Gate string

const (
	GateNone    Gate = ""
	GateDB      Gate = "db"      // needs MySQL
	GateSupport Gate = "support" // support.enabled
	GatePush    Gate = "push"    // support.push.enabled
)

// Job is one recurring task definition.
type Job struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	Spec        string `json:"spec"`
	Enabled     bool   `json:"enabled"`
	RunOnBoot   bool   `json:"runOnBoot"`
	Description string `json:"description"`
	Gate        Gate   `json:"-"`
}

// defaults is the built-in task list. Order is the order they are registered in.
var defaults = []Job{
	{Key: "booking_sla", Name: "Booking SLA watchdog", Spec: "@every 1m", Enabled: true, RunOnBoot: true, Gate: GateDB,
		Description: "breached agent-response / user-payment / KYC / docs timers are applied through the guarded transition"},
	{Key: "hold_release", Name: "Reservation hold release", Spec: "@every 1m", Enabled: true, RunOnBoot: true, Gate: GateDB,
		Description: "awaiting-payment bookings past their hold window move to price_expired"},
	{Key: "offer_expiry", Name: "Offer expiry", Spec: "@every 1m", Enabled: true, Gate: GateDB,
		Description: "active booking offers whose expires_at passed become expired"},
	{Key: "support_presence", Name: "Support presence sweep", Spec: "@every 30s", Enabled: true, Gate: GateSupport,
		Description: "TTL repair for presence rows left behind by a killed process"},
	{Key: "support_last_seen", Name: "Support last-seen flush", Spec: "@every 1m", Enabled: true, Gate: GateSupport,
		Description: "persists buffered online-actor last_seen timestamps"},
	{Key: "support_attachments", Name: "Support orphan attachments", Spec: "@every 1m", Enabled: true, Gate: GateSupport,
		Description: "rejects uploads never linked to a message"},
	{Key: "support_outbox", Name: "Support outbox sweep", Spec: "@every 1m", Enabled: true, Gate: GateDB,
		Description: "re-publishes persisted messages whose Kafka publish failed"},
	{Key: "support_push_retry", Name: "Support push retry", Spec: "@every 2m", Enabled: true, Gate: GatePush,
		Description: "re-attempts failed FCM dispatches until the attempt cap"},
	{Key: "recommendation_refresh", Name: "Recommendation engine", Spec: "@every 10m", Enabled: true, Gate: GateDB,
		Description: "rebuilds each enabled placement whose per-placement RefreshCron elapsed"},
	{Key: "ad_scheduler", Name: "Ad creative scheduler", Spec: "@every 1m", Enabled: true, Gate: GateDB,
		Description: "flips scheduled -> active at start and active -> expired at end"},
	{Key: "doc_expiry_warning", Name: "Document expiry warnings", Spec: "@daily", Enabled: true, Gate: GateDB,
		Description: "notifies users whose passport/ID expires within kyc.doc_expiry_warning_days"},
	{Key: "payout_prepare", Name: "Payout preparation", Spec: "@weekly", Enabled: true, Gate: GateDB,
		Description: "prepares payout rows on the payout.payout_schedule cadence"},
	{Key: "payment_settlement", Name: "Payment capture / void", Spec: "@every 10m", Enabled: true, Gate: GateDB,
		Description: "voids expired authorizations and captures completed bookings per payment settings"},
	{Key: "notification_retry", Name: "Notification delivery retry", Spec: "@every 3m", Enabled: true, Gate: GateDB,
		Description: "retries pending notifications on enabled channels until the attempt cap"},
	{Key: "refund_reconcile", Name: "Refund reconciliation", Spec: "@every 15m", Enabled: true, Gate: GateDB,
		Description: "retries pending provider refunds and fails them after the attempt cap"},
	{Key: "bloom_rebuild", Name: "Booking-code bloom rebuild", Spec: "@hourly", Enabled: true, Gate: GateDB,
		Description: "rebuilds the booking-code bloom filter from booking codes"},
}

// Jobs returns the effective job list: built-in defaults overlaid with `Timer.jobs` entries from
// config.yaml (matching on Key).
func Jobs() []Job {
	out := make([]Job, len(defaults))
	copy(out, defaults)

	for _, o := range global.GVA_CONFIG.Timer.Jobs {
		for i := range out {
			if out[i].Key != o.Name {
				continue
			}
			if o.Spec != "" {
				out[i].Spec = o.Spec
			}
			out[i].Enabled = o.Enabled
			out[i].RunOnBoot = o.RunOnBoot
		}
	}
	return out
}

// Active reports whether a job should run right now: enabled in config AND its feature gate open
// AND (for DB jobs) the database available. The admin registry reports this same value.
func (j Job) Active() bool {
	if !j.Enabled {
		return false
	}
	switch j.Gate {
	case GateDB:
		return global.GVA_DB != nil
	case GateSupport:
		return global.GVA_DB != nil && global.GVA_CONFIG.Support.Enabled
	case GatePush:
		return global.GVA_DB != nil && global.GVA_CONFIG.Support.Enabled && global.GVA_CONFIG.Support.Push.Enabled
	default:
		return true
	}
}

// RunState is the last in-process outcome of one task, shown by the admin job registry. It is
// intentionally in-memory: cron has no persistent run store, so this is "since process start".
type RunState struct {
	LastRun   *time.Time
	LastError string
}

var (
	runMu    sync.RWMutex
	runState = map[string]RunState{}
)

// RecordRun stores the outcome of one task run (called by the task guard).
func RecordRun(key string, at time.Time, err error) {
	runMu.Lock()
	defer runMu.Unlock()
	st := runState[key]
	st.LastRun = &at
	st.LastError = ""
	if err != nil {
		st.LastError = err.Error()
	}
	runState[key] = st
}

// LastRuns returns a snapshot of the in-process last-run state.
func LastRuns() map[string]RunState {
	runMu.RLock()
	defer runMu.RUnlock()
	out := make(map[string]RunState, len(runState))
	for k, v := range runState {
		out[k] = v
	}
	return out
}

// Find returns the effective definition for a task key.
func Find(key string) (Job, bool) {
	for _, j := range Jobs() {
		if j.Key == key {
			return j, true
		}
	}
	return Job{}, false
}
