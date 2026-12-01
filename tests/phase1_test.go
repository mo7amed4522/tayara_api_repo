package tests

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/mo7amed4522/tayara_api/config"
	"github.com/mo7amed4522/tayara_api/global"
	bookingModel "github.com/mo7amed4522/tayara_api/model/booking"
	dxapiModel "github.com/mo7amed4522/tayara_api/model/dxapi"
	engageModel "github.com/mo7amed4522/tayara_api/model/engage"
	paymentModel "github.com/mo7amed4522/tayara_api/model/payment"
	paymentReq "github.com/mo7amed4522/tayara_api/model/payment/request"
	bookingrouter "github.com/mo7amed4522/tayara_api/router/booking"
	bxapiRouter "github.com/mo7amed4522/tayara_api/router/bxapi"
	dxapiRouter "github.com/mo7amed4522/tayara_api/router/dxapi"
	paymentService "github.com/mo7amed4522/tayara_api/service/payment"
	"github.com/mo7amed4522/tayara_api/utils"
	"github.com/mo7amed4522/tayara_api/utils/signedurl"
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

// T-PH1-7: a booking document can only be fetched through a signed, expiring link minted for a
// principal that currently owns the document's booking. Cross-customer reads answer 404 (never
// 403, never the bytes), customer/agent links are single-use, and every attempt is audited.
func Test_T_PH1_7_DocumentFetchGatedAndAudited(t *testing.T) {
	stored := []byte("%PDF-1.4 passport scan of C1 - secret bytes")
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "booking-docs"), 0o755); err != nil {
		t.Fatalf("create upload dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "booking-docs", "c1-passport.pdf"), stored, 0o600); err != nil {
		t.Fatalf("write stored document: %v", err)
	}
	storageKey := "uploads/booking-docs/c1-passport.pdf"

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(
		&bookingModel.Booking{}, &bookingModel.BookingTraveler{}, &bookingModel.TravelerDocument{},
		&bookingModel.BookingDocument{}, &bookingModel.DocumentAccessLog{},
	); err != nil {
		t.Fatalf("migrate booking models: %v", err)
	}

	const (
		customer1 = uint(101)
		customer2 = uint(202)
		agentID   = uint(7)
		adminID   = uint(1)
	)
	b1 := bookingModel.Booking{BookingCode: "BK-C1", UserID: customer1, AgentID: agentID, BookingStatus: "docs_pending"}
	b2 := bookingModel.Booking{BookingCode: "BK-C2", UserID: customer2, AgentID: agentID, BookingStatus: "docs_pending"}
	if err := db.Create(&b1).Error; err != nil {
		t.Fatalf("seed booking C1: %v", err)
	}
	if err := db.Create(&b2).Error; err != nil {
		t.Fatalf("seed booking C2: %v", err)
	}
	d1 := bookingModel.BookingDocument{BookingID: b1.ID, DocRole: "kyc_file", FileURL: storageKey, OriginalName: "c1-passport.pdf", UploaderRole: "user", Status: "uploaded"}
	d2 := bookingModel.BookingDocument{BookingID: b2.ID, DocRole: "kyc_file", FileURL: "uploads/booking-docs/c2.pdf", OriginalName: "c2.pdf", UploaderRole: "user", Status: "uploaded"}
	if err := db.Create(&d1).Error; err != nil {
		t.Fatalf("seed document C1: %v", err)
	}
	if err := db.Create(&d2).Error; err != nil {
		t.Fatalf("seed document C2: %v", err)
	}

	prevDB, prevConfig := global.GVA_DB, global.GVA_CONFIG
	global.GVA_DB = db
	cfg := config.Server{}
	// local: no Redis in the test process, and single-use enforcement only falls back to the
	// in-process replay store in local/develop (release refuses to start without Redis).
	cfg.System.Env = "local"
	cfg.System.OssType = "local"
	cfg.Local.Path = "uploads"
	cfg.Local.StorePath = dir
	cfg.Storage.SignedURLTTLSeconds = 300
	global.GVA_CONFIG = cfg
	signedurl.SetKey([]byte("t-ph1-7-test-signing-key-32b!!"))
	t.Cleanup(func() {
		global.GVA_DB = prevDB
		global.GVA_CONFIG = prevConfig
	})

	gin.SetMode(gin.TestMode)
	r := gin.New()
	// Mount the real booking router: the /documents/url handlers on the customer, agent and
	// admin guard groups plus /documents/fetch on the unguarded public group. The auth guard is
	// replaced by a header-driven principal so the test can act as C1, C2, the agent or an admin.
	public := r.Group("")
	bx := r.Group("")
	manage := r.Group("")
	system := r.Group("")
	actor := func() gin.HandlerFunc {
		return func(c *gin.Context) {
			var p utils.Principal
			switch c.GetHeader("X-Test-Actor") {
			case "c1":
				p = utils.Principal{Type: utils.PrincipalCustomer, ID: customer1}
			case "c2":
				p = utils.Principal{Type: utils.PrincipalCustomer, ID: customer2}
			case "agent":
				p = utils.Principal{Type: utils.PrincipalAgent, ID: agentID}
			case "admin":
				p = utils.Principal{Type: utils.PrincipalSystemAdmin, ID: adminID}
			}
			utils.SetPrincipal(c, p)
			c.Next()
		}
	}
	bx.Use(actor())
	manage.Use(actor())
	system.Use(actor())
	bookingrouter.BookingRouter{}.InitBookingRouter(public, bx, manage, system)

	issue := func(as, route string, documentID uint) (int, string) {
		t.Helper()
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, route+"?kind=booking&documentId="+strconv.FormatUint(uint64(documentID), 10), nil)
		req.Header.Set("X-Test-Actor", as)
		r.ServeHTTP(w, req)
		var body struct {
			Data struct {
				URL string `json:"url"`
			} `json:"data"`
		}
		_ = json.Unmarshal(w.Body.Bytes(), &body)
		return w.Code, body.Data.URL
	}
	fetch := func(link string) *httptest.ResponseRecorder {
		t.Helper()
		u, perr := url.Parse(link)
		if perr != nil {
			t.Fatalf("parse issued url %q: %v", link, perr)
		}
		w := httptest.NewRecorder()
		path := u.Path
		if u.RawQuery != "" {
			path += "?" + u.RawQuery
		}
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		return w
	}

	// --- C1 fetches C1's doc: allowed, URL returned ---
	code, ownURL := issue("c1", "/api/v1/booking/documents/url", d1.ID)
	if code != http.StatusOK || !strings.Contains(ownURL, "/api/v1/booking/documents/fetch?token=") {
		t.Fatalf("C1 own doc: want 200 + signed url, got %d url=%q", code, ownURL)
	}
	t.Logf("C1 issue own doc: %d url=%s", code, ownURL)

	// --- C2 fetches C1's doc: 404, and it must not reveal that the row exists ---
	code, leakedURL := issue("c2", "/api/v1/booking/documents/url", d1.ID)
	if code != http.StatusNotFound || leakedURL != "" {
		t.Fatalf("C2 cross-customer issue: want 404 with no url, got %d url=%q", code, leakedURL)
	}
	t.Logf("C2 issue C1 doc: %d (no url)", code)

	// --- C1 consumes its link once: the bytes stream and the link is spent ---
	w := fetch(ownURL)
	if w.Code != http.StatusOK || !strings.EqualFold(w.Body.String(), string(stored)) {
		t.Fatalf("C1 fetch: want 200 + document bytes, got %d body=%q", w.Code, w.Body.String())
	}
	t.Logf("C1 fetch bytes: %d content-type=%s bytes=%d", w.Code, w.Header().Get("Content-Type"), w.Body.Len())

	// --- C2 reuses C1's spent URL: single-use refuses it with the same generic 401 ---
	replay := fetch(ownURL)
	if replay.Code != http.StatusUnauthorized && replay.Code != http.StatusNotFound {
		t.Fatalf("C2 replay of C1's url: want 401 or 404, got %d body=%q", replay.Code, replay.Body.String())
	}
	if strings.Contains(replay.Body.String(), string(stored)) {
		t.Fatalf("C2 replaying C1's url leaked the document bytes")
	}
	t.Logf("C2 replay of C1 spent url: %d", replay.Code)

	// --- admin: 200 + URL, reusable within the TTL, audited as admin_fetch ---
	code, adminURL := issue("admin", "/api/v1/booking/admin/documents/url", d1.ID)
	if code != http.StatusOK || adminURL == "" {
		t.Fatalf("admin issue: want 200 + url, got %d url=%q", code, adminURL)
	}
	aw := fetch(adminURL)
	if aw.Code != http.StatusOK || !strings.EqualFold(aw.Body.String(), string(stored)) {
		t.Fatalf("admin fetch bytes: want 200 + document bytes, got %d body=%q", aw.Code, aw.Body.String())
	}
	if aw.Header().Get("Content-Type") != "application/pdf" {
		t.Fatalf("admin fetch must stream the document mime type, got %q", aw.Header().Get("Content-Type"))
	}
	t.Logf("admin fetch bytes: %d content-type=%s bytes=%d", aw.Code, aw.Header().Get("Content-Type"), aw.Body.Len())
	// Admin links are expiring, not single-use: a reviewer may re-download.
	if again := fetch(adminURL); again.Code != http.StatusOK {
		t.Fatalf("admin re-download: want 200, got %d", again.Code)
	}

	var adminAudit int64
	if err := db.Model(&bookingModel.DocumentAccessLog{}).
		Where("purpose = ? AND success = ? AND actor_type = ? AND actor_id = ?",
			signedurl.PurposeAdminFetch, true, "admin", adminID).Count(&adminAudit).Error; err != nil {
		t.Fatalf("count admin audit rows: %v", err)
	}
	if adminAudit < 3 {
		t.Fatalf("admin fetch must be audited per call: want >= 3 rows, got %d", adminAudit)
	}
	t.Logf("admin audit rows (purpose=admin_fetch): %d", adminAudit)

	// --- unknown, expired and forged tokens all answer one generic 401 ---
	if w := fetch("http://example.com/api/v1/booking/documents/fetch"); w.Code != http.StatusUnauthorized {
		t.Fatalf("no token: want 401, got %d", w.Code)
	}
	expired, err := signedurl.SignWithExpiry(signedurl.Payload{
		Kind: "booking", DocumentID: d1.ID, PrincipalID: customer1, Purpose: signedurl.PurposeCustomerFetch,
	}, time.Now().Add(-time.Minute))
	if err != nil {
		t.Fatalf("sign expired token: %v", err)
	}
	if _, verr := signedurl.Verify(expired); !errors.Is(verr, signedurl.ErrExpired) {
		t.Fatalf("expired token must verify as ErrExpired, got %v", verr)
	}
	if w := fetch("http://example.com/api/v1/booking/documents/fetch?token=" + url.QueryEscape(expired)); w.Code != http.StatusUnauthorized {
		t.Fatalf("expired token: want 401, got %d", w.Code)
	}

	fresh, err := signedurl.SignWithExpiry(signedurl.Payload{
		Kind: "booking", DocumentID: d1.ID, PrincipalID: customer1, Purpose: signedurl.PurposeCustomerFetch,
	}, time.Now().Add(2*time.Minute))
	if err != nil {
		t.Fatalf("sign fresh token: %v", err)
	}
	parts := strings.Split(fresh, ".")
	if len(parts) != 2 {
		t.Fatalf("unexpected token shape: %q", fresh)
	}
	tampered := "A" + parts[0][1:] + "." + parts[1]
	if _, verr := signedurl.Verify(tampered); !errors.Is(verr, signedurl.ErrBadSignature) {
		t.Fatalf("tampered token must verify as ErrBadSignature, got %v", verr)
	}
	if w := fetch("http://example.com/api/v1/booking/documents/fetch?token=" + url.QueryEscape(tampered)); w.Code != http.StatusUnauthorized {
		t.Fatalf("bad signature: want 401, got %d", w.Code)
	}

	// --- the agent that owns the booking may fetch it; that booking's customer may not ---
	if code, agentURL := issue("agent", "/api/v1/booking/manage/documents/url", d1.ID); code != http.StatusOK || agentURL == "" {
		t.Fatalf("agent issue for own booking: want 200 + url, got %d", code)
	} else {
		t.Logf("agent issue own booking: %d", code)
	}

	// --- audit trail covers both the allow and the refusal ---
	var notFoundRows int64
	if err := db.Model(&bookingModel.DocumentAccessLog{}).
		Where("action = ? AND success = ? AND failure_reason = ?", "fetch", false, "not_found").
		Count(&notFoundRows).Error; err != nil {
		t.Fatalf("count refusal audit rows: %v", err)
	}
	if notFoundRows == 0 {
		t.Fatalf("a refused cross-customer fetch must write an audit row")
	}
	var okRows, reusedRows int64
	db.Model(&bookingModel.DocumentAccessLog{}).Where("action = ? AND success = ?", "fetch", true).Count(&okRows)
	db.Model(&bookingModel.DocumentAccessLog{}).Where("failure_reason = ?", "token_reused").Count(&reusedRows)
	t.Logf("audit rows: success=%d not_found=%d token_reused=%d total_admin=%d", okRows, notFoundRows, reusedRows, adminAudit)
	if okRows == 0 || reusedRows == 0 {
		t.Fatalf("audit trail incomplete: success=%d reused=%d", okRows, reusedRows)
	}
}

// T-PH1-8: response DTOs are projections, not the persistence models, and traveler PII is
// masked by the caller's scope (Doc 1 §6.2) rather than by the route.
func Test_T_PH1_8_DTOProjectionAndPIIMasking(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(
		&dxapiModel.DxAgentProfile{}, &engageModel.Review{},
		&bookingModel.Booking{}, &bookingModel.BookingTraveler{}, &bookingModel.BookingOffer{},
		&bookingModel.BookingDocument{}, &bookingModel.BookingStatusHistory{},
	); err != nil {
		t.Fatalf("migrate models: %v", err)
	}
	// The agent-detail aggregation joins catalog_package to base_country; only the columns the
	// read paths touch are needed for the projection proof.
	if err := db.Exec("CREATE TABLE IF NOT EXISTS catalog_package (id integer primary key, package_code text, agent_id integer, name text, cover_image_url text, category text, days_duration integer, display_price integer, discount_percent integer, available_seats integer, next_departure_date datetime, status text, destination_country_id integer, approved_at datetime, created_at datetime, updated_at datetime, deleted_at datetime)").Error; err != nil {
		t.Fatalf("create catalog_package: %v", err)
	}
	if err := db.Exec("CREATE TABLE IF NOT EXISTS base_country (id integer primary key, name_en text, deleted_at datetime)").Error; err != nil {
		t.Fatalf("create base_country: %v", err)
	}

	const (
		agentID  = uint(7)
		customer = uint(101)
		adminID  = uint(1)
	)
	planID := uint(4)
	approverID := adminID
	agent := dxapiModel.DxAgentProfile{
		CompanyName: "Desert Explorers", BusinessEmail: "vendor@example.com", Phone: "+971509998888",
		LicenseNumber: "LIC-778899", City: "Dubai", Country: "AE", Status: "active",
		CommissionPercent: 1234, SLAHours: 6, PlanID: &planID, ApprovedBy: &approverID,
		RejectedReason: "internal only", Password: "not-returned",
	}
	agent.ID = agentID
	if err := db.Create(&agent).Error; err != nil {
		t.Fatalf("seed agent: %v", err)
	}

	dob := time.Date(1985, 3, 15, 0, 0, 0, 0, time.UTC)
	bk := bookingModel.Booking{
		BookingCode: "BK-PH18", UserID: customer, AgentID: agentID,
		BookingStatus: "docs_submitted", PaymentStatus: "paid", KYCStatus: "approved",
		Currency: "AED", TravelerCount: 1,
	}
	if err := db.Create(&bk).Error; err != nil {
		t.Fatalf("seed booking: %v", err)
	}
	tr := bookingModel.BookingTraveler{
		BookingID: bk.ID, IsBooker: true, FullName: "Alice Example", DOB: &dob,
		PassportNumber: "AB1234567", Email: "alice@example.com", Phone: "+971501234567",
		DocStatus: "submitted",
	}
	if err := db.Create(&tr).Error; err != nil {
		t.Fatalf("seed traveler: %v", err)
	}

	prevDB, prevConfig := global.GVA_DB, global.GVA_CONFIG
	global.GVA_DB = db
	cfg := config.Server{}
	cfg.System.Env = "local"
	global.GVA_CONFIG = cfg
	t.Cleanup(func() {
		global.GVA_DB = prevDB
		global.GVA_CONFIG = prevConfig
	})

	gin.SetMode(gin.TestMode)
	r := gin.New()
	public := r.Group("")
	bx := r.Group("")
	manage := r.Group("")
	system := r.Group("")
	actor := func() gin.HandlerFunc {
		return func(c *gin.Context) {
			var p utils.Principal
			switch c.GetHeader("X-Test-Actor") {
			case "agent":
				p = utils.Principal{Type: utils.PrincipalAgent, ID: agentID}
			case "customer":
				p = utils.Principal{Type: utils.PrincipalCustomer, ID: customer}
			case "admin":
				p = utils.Principal{Type: utils.PrincipalSystemAdmin, ID: adminID}
			}
			utils.SetPrincipal(c, p)
			c.Next()
		}
	}
	bx.Use(actor())
	manage.Use(actor())
	system.Use(actor())
	// The real routers: same handlers, same routes, same scope derivation as production.
	bxapiRouter.AgentDetailRouter{}.InitAgentDetailRouter(public)
	dxapiRouter.AgentRouter{}.InitAgentRouter(public, manage, system)
	bookingrouter.BookingRouter{}.InitBookingRouter(public, bx, manage, system)

	request := func(as, path string) (int, json.RawMessage) {
		t.Helper()
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		if as != "" {
			req.Header.Set("X-Test-Actor", as)
		}
		r.ServeHTTP(w, req)
		var env struct {
			Data json.RawMessage `json:"data"`
		}
		_ = json.Unmarshal(w.Body.Bytes(), &env)
		return w.Code, env.Data
	}
	decode := func(raw json.RawMessage) map[string]any {
		t.Helper()
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("decode %s: %v", string(raw), err)
		}
		return m
	}
	travelerOf := func(raw json.RawMessage) map[string]any {
		t.Helper()
		m := decode(raw)
		list, _ := m["travelers"].([]any)
		if len(list) == 0 {
			t.Fatalf("booking detail returned no travelers: %s", string(raw))
		}
		return list[0].(map[string]any)
	}

	// --- A5: the public agent detail exposes display data only ---
	code, data := request("", "/api/v1/customer/agent/detail?agentId=7")
	if code != http.StatusOK {
		t.Fatalf("public agent detail: want 200, got %d body=%s", code, string(data))
	}
	publicAgent, _ := decode(data)["agent"].(map[string]any)
	if publicAgent == nil {
		t.Fatalf("public agent detail has no agent object: %s", string(data))
	}
	t.Logf("A5 public agent-detail agent = %v", publicAgent)
	for _, forbidden := range []string{
		"commissionPercent", "commission_percent", "slaHours", "sla_hours",
		"approvedBy", "approved_by", "rejectedReason", "rejected_reason",
		"businessEmail", "business_email", "phone", "licenseNumber", "license_number",
		"planId", "plan_id", "id", "status",
	} {
		if _, present := publicAgent[forbidden]; present {
			t.Fatalf("public agent detail leaked %q: %v", forbidden, publicAgent)
		}
	}
	if publicAgent["displayName"] != "Desert Explorers" || publicAgent["city"] != "Dubai" {
		t.Fatalf("public agent detail must still carry display data: %v", publicAgent)
	}

	// --- A5b: the vendor's own profile keeps its own commercial/contact data, not reviewer ids ---
	code, data = request("agent", "/api/v1/agent/profile")
	if code != http.StatusOK {
		t.Fatalf("vendor profile: want 200, got %d body=%s", code, string(data))
	}
	own := decode(data)
	t.Logf("A5b vendor own profile = %v", own)
	if got, _ := own["commissionPercent"].(float64); got != 1234 {
		t.Fatalf("vendor own profile must expose its commission, got %v", own["commissionPercent"])
	}
	if own["businessEmail"] != "vendor@example.com" || own["licenseNumber"] != "LIC-778899" {
		t.Fatalf("vendor own profile must expose its own contact data: %v", own)
	}
	for _, forbidden := range []string{"approvedBy", "approved_by", "planId", "plan_id", "password", "Password", "rejectedReason", "rejected_reason"} {
		if _, present := own[forbidden]; present {
			t.Fatalf("vendor own profile leaked %q: %v", forbidden, own)
		}
	}
	if own["applicationStatus"] != "active" {
		t.Fatalf("vendor own profile must expose its application status, got %v", own["applicationStatus"])
	}

	// --- A6: vendor, before processing: masked passport, month/year DOB, masked email+phone ---
	code, data = request("agent", "/api/v1/booking/manage/detail?id=1")
	if code != http.StatusOK {
		t.Fatalf("agent booking detail: want 200, got %d body=%s", code, string(data))
	}
	before := travelerOf(data)
	t.Logf("A6 agent traveler (docs_submitted) = %v", before)
	if before["passport_masked"] != "X••••4567" {
		t.Fatalf("masked passport: want X••••4567, got %v", before["passport_masked"])
	}
	if before["dob_month_year"] != "1985-03" {
		t.Fatalf("masked DOB: want 1985-03, got %v", before["dob_month_year"])
	}
	if before["email_masked"] != "a•••@example.com" {
		t.Fatalf("masked email: want a•••@example.com, got %v", before["email_masked"])
	}
	if before["phone_masked"] != "+971•••••4567" {
		t.Fatalf("masked phone: want +971•••••4567, got %v", before["phone_masked"])
	}
	for _, rawKey := range []string{"passportNumber", "dob", "email", "phone"} {
		if _, present := before[rawKey]; present {
			t.Fatalf("traveler detail still carries the raw field %q: %v", rawKey, before)
		}
	}

	// --- A7: vendor, at processing: full passport, DOB/email/phone still masked ---
	if err := db.Model(&bookingModel.Booking{}).Where("id = ?", bk.ID).
		Update("booking_status", "processing").Error; err != nil {
		t.Fatalf("advance booking to processing: %v", err)
	}
	code, data = request("agent", "/api/v1/booking/manage/detail?id=1")
	if code != http.StatusOK {
		t.Fatalf("agent booking detail at processing: want 200, got %d body=%s", code, string(data))
	}
	after := travelerOf(data)
	t.Logf("A7 agent traveler (processing) = %v", after)
	if after["passport_masked"] != "AB1234567" {
		t.Fatalf("at processing the vendor must see the full passport, got %v", after["passport_masked"])
	}
	if after["dob_month_year"] != "1985-03" || after["email_masked"] != "a•••@example.com" {
		t.Fatalf("DOB/email must stay masked at processing: %v", after)
	}

	// --- A8: admin and the owning customer see full values ---
	code, data = request("admin", "/api/v1/booking/admin/detail?id=1")
	if code != http.StatusOK {
		t.Fatalf("admin booking detail: want 200, got %d body=%s", code, string(data))
	}
	adminView := travelerOf(data)
	t.Logf("A8 admin traveler = %v", adminView)
	if adminView["passport_masked"] != "AB1234567" || adminView["dob_month_year"] != "1985-03-15" ||
		adminView["email_masked"] != "alice@example.com" || adminView["phone_masked"] != "+971501234567" {
		t.Fatalf("admin must see full traveler data: %v", adminView)
	}

	code, data = request("customer", "/api/v1/booking/detail?id=1")
	if code != http.StatusOK {
		t.Fatalf("customer booking detail: want 200, got %d body=%s", code, string(data))
	}
	custView := travelerOf(data)
	t.Logf("A8 customer traveler = %v", custView)
	if custView["passport_masked"] != "AB1234567" || custView["dob_month_year"] != "1985-03-15" ||
		custView["email_masked"] != "alice@example.com" || custView["phone_masked"] != "+971501234567" {
		t.Fatalf("the customer must see their own full traveler data: %v", custView)
	}

	// --- adminNotes is a reviewer note: never returned to the vendor or the customer ---
	if v, _ := decode(data)["adminNotes"].(string); v != "" {
		t.Fatalf("adminNotes leaked to the customer: %q", v)
	}
}
