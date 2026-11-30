package tests

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/mo7amed4522/tayara_api/config"
	"github.com/mo7amed4522/tayara_api/global"
	paymentModel "github.com/mo7amed4522/tayara_api/model/payment"
	paymentReq "github.com/mo7amed4522/tayara_api/model/payment/request"
	paymentService "github.com/mo7amed4522/tayara_api/service/payment"
	"github.com/mo7amed4522/tayara_api/utils"
	"gorm.io/gorm"
)

// T-PH1-6: the 0-sentinel is gone. An unscoped list is refused (error in
// release, panic in dev) instead of silently returning every row; an agent
// scope returns only that agent's rows; ScopeAll returns everything.
func Test_T_PH1_6_ScopedReadsFailClosed(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&paymentModel.CommissionRecord{}, &paymentModel.Payout{}); err != nil {
		t.Fatalf("migrate payment models: %v", err)
	}
	commissions := []paymentModel.CommissionRecord{
		{BookingID: 1, AgentID: 42, Status: "captured"},
		{BookingID: 2, AgentID: 42, Status: "captured"},
		{BookingID: 3, AgentID: 7, Status: "captured"},
	}
	if err := db.Create(&commissions).Error; err != nil {
		t.Fatalf("seed commissions: %v", err)
	}
	payouts := []paymentModel.Payout{
		{BookingID: 1, AgentID: 42, PayoutStatus: "pending"},
		{BookingID: 2, AgentID: 42, PayoutStatus: "paid"},
		{BookingID: 3, AgentID: 7, PayoutStatus: "pending"},
	}
	if err := db.Create(&payouts).Error; err != nil {
		t.Fatalf("seed payouts: %v", err)
	}

	prevDB, prevConfig := global.GVA_DB, global.GVA_CONFIG
	global.GVA_DB = db
	global.GVA_CONFIG = config.Server{}
	t.Cleanup(func() {
		global.GVA_DB = prevDB
		global.GVA_CONFIG = prevConfig
	})

	svc := paymentService.PaymentServices{}
	commissionReq := paymentReq.CommissionPageReq{}
	commissionReq.Page, commissionReq.PageSize = 1, 50
	payoutReq := paymentReq.PayoutPageReq{}
	payoutReq.Page, payoutReq.PageSize = 1, 50

	// --- release: an unscoped read returns ErrUnscopedRead, never all rows ---
	global.GVA_CONFIG.System.Env = "release"

	list, total, _, err := svc.ListCommission(utils.Scope{}, commissionReq)
	if !errors.Is(err, utils.ErrUnscopedRead) {
		t.Fatalf("unscoped ListCommission must fail closed, got err=%v total=%d rows=%d", err, total, len(list))
	}
	if list != nil || total != 0 {
		t.Fatalf("unscoped ListCommission leaked rows: total=%d rows=%d", total, len(list))
	}

	plist, ptotal, _, err := svc.ListPayouts(utils.Scope{}, payoutReq)
	if !errors.Is(err, utils.ErrUnscopedRead) {
		t.Fatalf("unscoped ListPayouts must fail closed, got err=%v total=%d rows=%d", err, ptotal, len(plist))
	}
	if plist != nil || ptotal != 0 {
		t.Fatalf("unscoped ListPayouts leaked rows: total=%d rows=%d", ptotal, len(plist))
	}

	// --- dev: the same call panics so the bug is visible immediately ---
	global.GVA_CONFIG.System.Env = "local"
	func() {
		defer func() {
			r := recover()
			if r == nil {
				t.Fatalf("unscoped ListCommission must panic in dev")
			}
			if msg := fmt.Sprint(r); !strings.Contains(msg, "unscoped read: payment.ListCommission") {
				t.Fatalf("dev panic message not actionable: %q", msg)
			}
			t.Logf("dev panic: %v", r)
		}()
		_, _, _, _ = svc.ListCommission(utils.Scope{}, commissionReq)
	}()

	// --- scoped: agent 42 sees its own rows only ---
	global.GVA_CONFIG.System.Env = "release"
	list, total, _, err = svc.ListCommission(utils.ScopeForAgent(42), commissionReq)
	if err != nil {
		t.Fatalf("agent-scoped ListCommission: %v", err)
	}
	if total != 2 || len(list) != 2 {
		t.Fatalf("agent scope 42: want 2 rows, got total=%d rows=%d", total, len(list))
	}
	for _, r := range list {
		if r.AgentID != 42 {
			t.Fatalf("agent scope 42 leaked agent %d's row", r.AgentID)
		}
	}
	t.Logf("ScopeForAgent(42) commissions: total=%d rows=%d", total, len(list))

	plist, ptotal, _, err = svc.ListPayouts(utils.ScopeForAgent(42), payoutReq)
	if err != nil {
		t.Fatalf("agent-scoped ListPayouts: %v", err)
	}
	if ptotal != 2 || len(plist) != 2 {
		t.Fatalf("agent scope 42 payouts: want 2 rows, got total=%d rows=%d", ptotal, len(plist))
	}
	for _, p := range plist {
		if p.AgentID != 42 {
			t.Fatalf("agent scope 42 payouts leaked agent %d's row", p.AgentID)
		}
	}
	t.Logf("ScopeForAgent(42) payouts: total=%d rows=%d", ptotal, len(plist))

	// --- admin: ScopeAll sees everything (the ceo/finance path) ---
	list, total, _, err = svc.ListCommission(utils.ScopeForAll(), commissionReq)
	if err != nil {
		t.Fatalf("all-scoped ListCommission: %v", err)
	}
	if total != 3 || len(list) != 3 {
		t.Fatalf("ScopeAll commissions: want 3 rows, got total=%d rows=%d", total, len(list))
	}
	t.Logf("ScopeForAll() commissions: total=%d rows=%d", total, len(list))

	plist, ptotal, _, err = svc.ListPayouts(utils.ScopeForAll(), payoutReq)
	if err != nil {
		t.Fatalf("all-scoped ListPayouts: %v", err)
	}
	if ptotal != 3 || len(plist) != 3 {
		t.Fatalf("ScopeAll payouts: want 3 rows, got total=%d rows=%d", ptotal, len(plist))
	}
	t.Logf("ScopeForAll() payouts: total=%d rows=%d", ptotal, len(plist))
}
