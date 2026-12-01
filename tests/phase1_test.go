package tests

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	bxapiApi "github.com/mo7amed4522/tayara_api/api/v1/bxapi"
	dxapiApi "github.com/mo7amed4522/tayara_api/api/v1/dxapi"
	systemApi "github.com/mo7amed4522/tayara_api/api/v1/system"
	"github.com/mo7amed4522/tayara_api/config"
	"github.com/mo7amed4522/tayara_api/constants"
	"github.com/mo7amed4522/tayara_api/global"
	"github.com/mo7amed4522/tayara_api/middleware"
	bookingModel "github.com/mo7amed4522/tayara_api/model/booking"
	bxapiModel "github.com/mo7amed4522/tayara_api/model/bxapi"
	dxapiModel "github.com/mo7amed4522/tayara_api/model/dxapi"
	engageModel "github.com/mo7amed4522/tayara_api/model/engage"
	paymentModel "github.com/mo7amed4522/tayara_api/model/payment"
	paymentReq "github.com/mo7amed4522/tayara_api/model/payment/request"
	systemModel "github.com/mo7amed4522/tayara_api/model/system"
	systemReq "github.com/mo7amed4522/tayara_api/model/system/request"
	bookingrouter "github.com/mo7amed4522/tayara_api/router/booking"
	bxapiRouter "github.com/mo7amed4522/tayara_api/router/bxapi"
	dxapiRouter "github.com/mo7amed4522/tayara_api/router/dxapi"
	paymentrouter "github.com/mo7amed4522/tayara_api/router/payment"
	systemRouter "github.com/mo7amed4522/tayara_api/router/system"
	paymentService "github.com/mo7amed4522/tayara_api/service/payment"
	systemService "github.com/mo7amed4522/tayara_api/service/system"
	"github.com/mo7amed4522/tayara_api/utils"
	"github.com/mo7amed4522/tayara_api/utils/signedurl"
	"github.com/songzhibin97/gkit/cache/local_cache"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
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

// --- PH1-9: a password reset must evict every existing session of the account ---

// ph19AgentLogin adapts an agent row to the system.Login interface the mint path expects.
type ph19AgentLogin struct{ agent dxapiModel.DxAgentProfile }

func (a ph19AgentLogin) GetUsername() string { return a.agent.CompanyName }
func (a ph19AgentLogin) GetNickname() string { return a.agent.CompanyName }
func (a ph19AgentLogin) GetUserId() uint     { return a.agent.ID }
func (a ph19AgentLogin) GetUserInfo() any    { return a.agent }
func (a ph19AgentLogin) GetSessionEpoch() uint {
	return a.agent.SessionEpoch
}

type ph19Env struct {
	r        *gin.Engine
	db       *gorm.DB
	adminX   systemModel.SysAdminProfile
	adminY   systemModel.SysAdminProfile
	agent    dxapiModel.DxAgentProfile
	customer bxapiModel.BxsUserProfile
}

// newPH19Env builds an sqlite-backed server with the REAL guards mounted on one protected
// route per domain, plus the legacy admin guard (the only path with a refresh block).
func newPH19Env(t *testing.T, adminXPassword string) *ph19Env {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(
		&systemModel.SysAdminProfile{}, &systemModel.PasswordReset{},
		&dxapiModel.DxAgentProfile{}, &bxapiModel.BxsUserProfile{},
	); err != nil {
		t.Fatalf("migrate identity models: %v", err)
	}
	prevDB, prevConfig, prevCache, prevLog := global.GVA_DB, global.GVA_CONFIG, global.BlackCache, global.GVA_LOG
	global.GVA_DB = db
	global.BlackCache = local_cache.NewCache()
	if global.GVA_LOG == nil {
		global.GVA_LOG = zap.NewNop()
	}
	cfg := config.Server{}
	cfg.System.Env = "local"
	cfg.JWT.SigningKey = "ph19-admin-signing-key-32-bytes!!"
	cfg.JWT.AgentSigningKey = "ph19-agent-signing-key-32-bytes!!"
	cfg.JWT.CustomerSigningKey = "ph19-customer-signing-key-32-char"
	cfg.JWT.Issuer = "tayara-ph19"
	cfg.JWT.ExpiresTime = "1h"
	// Buffer longer than the lifetime: the legacy guard refreshes on every request, which is
	// how T-PH1-9d reaches the refresh block deterministically.
	cfg.JWT.BufferTime = "2h"
	global.GVA_CONFIG = cfg
	t.Cleanup(func() {
		global.GVA_DB = prevDB
		global.GVA_CONFIG = prevConfig
		global.BlackCache = prevCache
		global.GVA_LOG = prevLog
	})

	env := &ph19Env{db: db}
	env.adminX = systemModel.SysAdminProfile{Username: "x-admin", Email: "x@example.com", Password: utils.BcryptHash(adminXPassword)}
	if err := db.Create(&env.adminX).Error; err != nil {
		t.Fatalf("seed admin X: %v", err)
	}
	env.adminY = systemModel.SysAdminProfile{Username: "y-admin", Email: "y@example.com", Password: utils.BcryptHash("y-pass")}
	if err := db.Create(&env.adminY).Error; err != nil {
		t.Fatalf("seed admin Y: %v", err)
	}
	env.agent = dxapiModel.DxAgentProfile{
		CompanyName: "ph19-agent", BusinessEmail: "agent@example.com", Status: "active",
		Password: utils.BcryptHash("agent-pass"),
	}
	if err := db.Create(&env.agent).Error; err != nil {
		t.Fatalf("seed agent: %v", err)
	}
	env.customer = bxapiModel.BxsUserProfile{
		FullName: "Ph Nineteen", Username: "ph19-user", Email: "user@example.com",
		Password: utils.BcryptHash("user-pass"), Status: "active",
	}
	if err := db.Create(&env.customer).Error; err != nil {
		t.Fatalf("seed customer: %v", err)
	}

	gin.SetMode(gin.TestMode)
	env.r = gin.New()
	ok := func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) }
	env.r.GET("/admin/ping", middleware.SystemJWTAuth(), ok)
	env.r.GET("/agent/ping", middleware.ManageJWTAuth(), ok)
	env.r.GET("/customer/ping", middleware.BxDomainJWTAuth(), ok)
	env.r.GET("/legacy/admin/ping", middleware.JWTAuth(), ok)
	return env
}

// setResetToken inserts a one-time reset row for the subject email and returns the raw token.
// Hash format mirrors service/system.hashToken (sha256 hex).
func (e *ph19Env) setResetToken(t *testing.T, email string) string {
	t.Helper()
	raw := "ph19-reset-token-" + email
	sum := sha256.Sum256([]byte(raw))
	expires := time.Now().Add(30 * time.Minute)
	if err := e.db.Create(&systemModel.PasswordReset{
		Email: email, Role: "admin", TokenHash: hex.EncodeToString(sum[:]), ExpiresAt: &expires,
	}).Error; err != nil {
		t.Fatalf("seed reset token: %v", err)
	}
	return raw
}

// resetAdmin drives the REAL reset service (the same call the public endpoint makes).
func (e *ph19Env) resetAdmin(t *testing.T, email, newPassword string) {
	t.Helper()
	token := e.setResetToken(t, email)
	svc := &systemService.SysAdminProfileServices{}
	if err := svc.ResetPassword(systemReq.SysResetPasswordReq{
		Token: token, NewPassword: newPassword,
	}); err != nil {
		t.Fatalf("reset password: %v", err)
	}
}

func (e *ph19Env) call(header, route, token string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, route, nil)
	req.Header.Set(header, token)
	e.r.ServeHTTP(w, req)
	return w
}

func (e *ph19Env) adminToken(t *testing.T, admin systemModel.SysAdminProfile) string {
	t.Helper()
	token, _, err := utils.LoginTokenWithAuthority(&admin, constants.AuthoritySystem)
	if err != nil {
		t.Fatalf("mint admin token: %v", err)
	}
	return token
}

// T-PH1-9a: a session that existed before the reset is rejected afterwards.
func Test_T_PH1_9a_OldSessionRejectedAfterReset(t *testing.T) {
	env := newPH19Env(t, "old-pass")
	t1 := env.adminToken(t, env.adminX)

	if w := env.call("S-token", "/admin/ping", t1); w.Code != http.StatusOK {
		t.Fatalf("pre-reset session: want 200, got %d body=%s", w.Code, w.Body.String())
	}
	env.resetAdmin(t, env.adminX.Email, "new-pass")

	w := env.call("S-token", "/admin/ping", t1)
	t.Logf("A9 old session after reset: %d body=%s", w.Code, strings.TrimSpace(w.Body.String()))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("old session must be rejected after reset: want 401, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "session expired, please log in again") {
		t.Fatalf("revoked-session message must be user-readable, got %s", w.Body.String())
	}
}

// T-PH1-9b: the account can log in with the new password and that session works.
func Test_T_PH1_9b_NewSessionWorksAfterReset(t *testing.T) {
	env := newPH19Env(t, "old-pass")
	env.resetAdmin(t, env.adminX.Email, "new-pass")

	var reloaded systemModel.SysAdminProfile
	if err := env.db.Where("id = ?", env.adminX.ID).First(&reloaded).Error; err != nil {
		t.Fatalf("reload admin: %v", err)
	}
	if !utils.BcryptCheck("new-pass", reloaded.Password) {
		t.Fatal("the stored password was not replaced by the reset")
	}
	if reloaded.PasswordChangedAt == nil {
		t.Fatal("the reset did not stamp password_changed_at")
	}
	if reloaded.SessionEpoch != env.adminX.SessionEpoch+1 {
		t.Fatalf("the reset must increment the session epoch: before=%d after=%d",
			env.adminX.SessionEpoch, reloaded.SessionEpoch)
	}

	t2 := env.adminToken(t, reloaded)
	w := env.call("S-token", "/admin/ping", t2)
	t.Logf("A9 new session after reset: %d body=%s", w.Code, strings.TrimSpace(w.Body.String()))
	if w.Code != http.StatusOK {
		t.Fatalf("a session created after the reset must work: want 200, got %d", w.Code)
	}
}

// T-PH1-9c: resetting X leaves every other account's sessions alone, on every domain.
func Test_T_PH1_9c_OtherUsersUnaffected(t *testing.T) {
	env := newPH19Env(t, "old-pass")
	t3 := env.adminToken(t, env.adminY)
	agentToken := func() string {
		token, _, err := utils.LoginAgentToken(ph19AgentLogin{agent: env.agent})
		if err != nil {
			t.Fatalf("mint agent token: %v", err)
		}
		return token
	}
	customerToken := func() string {
		token, _, err := utils.LoginCustomerToken(&env.customer)
		if err != nil {
			t.Fatalf("mint customer token: %v", err)
		}
		return token
	}
	a1, c1 := agentToken(), customerToken()

	env.resetAdmin(t, env.adminX.Email, "new-pass")

	if w := env.call("S-token", "/admin/ping", t3); w.Code != http.StatusOK {
		t.Fatalf("another admin must be unaffected by X's reset: want 200, got %d", w.Code)
	}
	if w := env.call("A-token", "/agent/ping", a1); w.Code != http.StatusOK {
		t.Fatalf("an agent must be unaffected by an admin reset: want 200, got %d", w.Code)
	}
	if w := env.call("X-token", "/customer/ping", c1); w.Code != http.StatusOK {
		t.Fatalf("a customer must be unaffected by an admin reset: want 200, got %d", w.Code)
	}
}

// T-PH1-9d: the legacy guard's refresh block cannot resurrect a revoked session.
func Test_T_PH1_9d_RefreshRejectedAfterReset(t *testing.T) {
	env := newPH19Env(t, "old-pass")
	t1 := env.adminToken(t, env.adminX)

	first := env.call("x-token", "/legacy/admin/ping", t1)
	if first.Code != http.StatusOK || first.Header().Get("new-token") == "" {
		t.Fatalf("pre-reset refresh path: want 200 + new-token, got %d header=%q",
			first.Code, first.Header().Get("new-token"))
	}
	t.Logf("A10 pre-reset refresh issued a new token (len=%d)", len(first.Header().Get("new-token")))

	env.resetAdmin(t, env.adminX.Email, "new-pass")

	w := env.call("x-token", "/legacy/admin/ping", t1)
	t.Logf("A10 refresh of a revoked token: %d new-token=%q body=%s",
		w.Code, w.Header().Get("new-token"), strings.TrimSpace(w.Body.String()))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("a revoked token must not be refreshable: want 401, got %d", w.Code)
	}
	if w.Header().Get("new-token") != "" {
		t.Fatal("a revoked token must not receive a refreshed token")
	}
}

// T-PH1-9e: the same revocation service evicts agent and customer sessions. Neither domain
// has a reset endpoint today, so the shared function a future reset will call is exercised
// directly — the guard behaviour is identical to the admin case above.
func Test_T_PH1_9e_AgentAndCustomerDomainsRevoked(t *testing.T) {
	env := newPH19Env(t, "old-pass")
	jwtSvc := systemService.JwtService{}

	agentA, _, err := utils.LoginAgentToken(ph19AgentLogin{agent: env.agent})
	if err != nil {
		t.Fatalf("mint agent token: %v", err)
	}
	if w := env.call("A-token", "/agent/ping", agentA); w.Code != http.StatusOK {
		t.Fatalf("agent pre-revocation: want 200, got %d", w.Code)
	}
	if err := jwtSvc.RevokeSessions(nil, utils.PrincipalAgent, env.agent.ID); err != nil {
		t.Fatalf("revoke agent sessions: %v", err)
	}
	if w := env.call("A-token", "/agent/ping", agentA); w.Code != http.StatusUnauthorized {
		t.Fatalf("agent token must be rejected after revocation: want 401, got %d", w.Code)
	}
	// A real login reloads the row, so the fresh token carries the new epoch.
	if err := env.db.First(&env.agent, env.agent.ID).Error; err != nil {
		t.Fatalf("reload agent: %v", err)
	}
	agentB, _, err := utils.LoginAgentToken(ph19AgentLogin{agent: env.agent})
	if err != nil {
		t.Fatalf("re-mint agent token: %v", err)
	}
	if w := env.call("A-token", "/agent/ping", agentB); w.Code != http.StatusOK {
		t.Fatalf("a fresh agent session must work: want 200, got %d", w.Code)
	}

	customerA, _, err := utils.LoginCustomerToken(&env.customer)
	if err != nil {
		t.Fatalf("mint customer token: %v", err)
	}
	if w := env.call("X-token", "/customer/ping", customerA); w.Code != http.StatusOK {
		t.Fatalf("customer pre-revocation: want 200, got %d", w.Code)
	}
	if err := jwtSvc.RevokeSessions(nil, utils.PrincipalCustomer, env.customer.ID); err != nil {
		t.Fatalf("revoke customer sessions: %v", err)
	}
	if w := env.call("X-token", "/customer/ping", customerA); w.Code != http.StatusUnauthorized {
		t.Fatalf("customer token must be rejected after revocation: want 401, got %d", w.Code)
	}
	if err := env.db.First(&env.customer, env.customer.ID).Error; err != nil {
		t.Fatalf("reload customer: %v", err)
	}
	customerB, _, err := utils.LoginCustomerToken(&env.customer)
	if err != nil {
		t.Fatalf("re-mint customer token: %v", err)
	}
	if w := env.call("X-token", "/customer/ping", customerB); w.Code != http.StatusOK {
		t.Fatalf("a fresh customer session must work: want 200, got %d", w.Code)
	}
	// The failure path must be an error, never a silent success: a reset that cannot revoke
	// has to tell the caller (A11).
	if err := jwtSvc.RevokeSessions(nil, utils.PrincipalAgent, 987654); err == nil {
		t.Fatal("revoking sessions for a missing account must return an error")
	}
	if err := jwtSvc.RevokeSessions(nil, utils.PrincipalNone, env.agent.ID); err == nil {
		t.Fatal("revoking an unknown principal type must return an error")
	}
	t.Log("agent and customer domains: old sessions revoked, fresh sessions accepted")
}

// ---------------------------------------------------------------------------
// T-PH1-10: public system-admin registration is rate-limited per IP and every
// attempt, accepted or rejected, appends a row to sys_account_audit.
// ---------------------------------------------------------------------------

const ph110SuperAdminKey = "ph110-super-admin-key"

type ph110Env struct {
	t  *testing.T
	r  *gin.Engine
	db *gorm.DB
}

// newPH110Env mounts the REAL system router (so the route's rate-limit middleware is the one
// under test) on an sqlite-backed engine.
func newPH110Env(t *testing.T) *ph110Env {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&systemModel.SysAdminProfile{}, &systemModel.SysAccountAuditRecord{}); err != nil {
		t.Fatalf("migrate system models: %v", err)
	}
	prevDB, prevConfig, prevCache, prevLog := global.GVA_DB, global.GVA_CONFIG, global.BlackCache, global.GVA_LOG
	global.GVA_DB = db
	global.BlackCache = local_cache.NewCache()
	if global.GVA_LOG == nil {
		global.GVA_LOG = zap.NewNop()
	}
	cfg := config.Server{}
	cfg.System.Env = "local"
	cfg.System.SuperAdminKey = ph110SuperAdminKey
	global.GVA_CONFIG = cfg
	t.Cleanup(func() {
		global.GVA_DB = prevDB
		global.GVA_CONFIG = prevConfig
		global.BlackCache = prevCache
		global.GVA_LOG = prevLog
	})

	gin.SetMode(gin.TestMode)
	env := &ph110Env{t: t, db: db, r: gin.New()}
	systemRouter.SysAdminProfileRouter{}.InitSysAdminProfileRouter(env.r.Group(""), env.r.Group(""))
	return env
}

// register posts a valid registration payload from the given client ip.
func (e *ph110Env) register(ip, key, email string) *httptest.ResponseRecorder {
	e.t.Helper()
	body := fmt.Sprintf(`{"userName":%q,"password":"ph110-password","email":%q}`, "u+"+email, email)
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/system/register", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("X-Admin-Key", key)
	}
	req.RemoteAddr = ip + ":34567"
	e.r.ServeHTTP(w, req)
	return w
}

func (e *ph110Env) auditRows() []systemModel.SysAccountAuditRecord {
	e.t.Helper()
	var rows []systemModel.SysAccountAuditRecord
	if err := e.db.Order("id asc").Find(&rows).Error; err != nil {
		e.t.Fatalf("read audit rows: %v", err)
	}
	return rows
}

func (e *ph110Env) auditRowsByReason(reason string) []systemModel.SysAccountAuditRecord {
	e.t.Helper()
	var rows []systemModel.SysAccountAuditRecord
	if err := e.db.Where("action = ? AND failure_reason = ?", "admin.registration.create", reason).
		Order("id asc").Find(&rows).Error; err != nil {
		e.t.Fatalf("read audit rows by reason %q: %v", reason, err)
	}
	return rows
}

func (e *ph110Env) adminCount(email string) int64 {
	e.t.Helper()
	var n int64
	if err := e.db.Model(&systemModel.SysAdminProfile{}).Where("email = ?", email).Count(&n).Error; err != nil {
		e.t.Fatalf("count admins: %v", err)
	}
	return n
}

// A: five registrations per IP are accepted, the sixth is rejected and creates no account.
func Test_T_PH1_10a_RegistrationRateLimit(t *testing.T) {
	env := newPH110Env(t)
	const ip = "10.30.10.1"
	for i := 1; i <= 5; i++ {
		email := fmt.Sprintf("a%d@example.com", i)
		w := env.register(ip, ph110SuperAdminKey, email)
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"code":0`) {
			t.Fatalf("registration %d from %s must succeed: status=%d body=%s", i, ip, w.Code, w.Body.String())
		}
		if env.adminCount(email) != 1 {
			t.Fatalf("accepted registration %d did not create the account", i)
		}
	}
	w := env.register(ip, ph110SuperAdminKey, "a6@example.com")
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("6th registration must be rate limited: want 429, got %d body=%s", w.Code, w.Body.String())
	}
	if env.adminCount("a6@example.com") != 0 {
		t.Fatal("a rate-limited registration must not create an account")
	}
	// Per-IP, not global: another address still has its own budget.
	if w := env.register("10.30.10.2", ph110SuperAdminKey, "a7@example.com"); w.Code != http.StatusOK {
		t.Fatalf("a different ip must not inherit the exhausted budget: want 200, got %d body=%s", w.Code, w.Body.String())
	}
	t.Logf("A: 5 accepted, 6th rejected status=%d body=%s; another ip accepted", w.Code, w.Body.String())
}

// B: a successful registration writes action/outcome/target/ip/actor-hash.
func Test_T_PH1_10b_SuccessWritesAuditRow(t *testing.T) {
	env := newPH110Env(t)
	const ip = "10.30.20.1"
	w := env.register(ip, ph110SuperAdminKey, "b@example.com")
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"code":0`) {
		t.Fatalf("registration must succeed: status=%d body=%s", w.Code, w.Body.String())
	}
	var admin systemModel.SysAdminProfile
	if err := env.db.Where("email = ?", "b@example.com").First(&admin).Error; err != nil {
		t.Fatalf("load created admin: %v", err)
	}
	rows := env.auditRows()
	if len(rows) != 1 {
		t.Fatalf("want exactly 1 audit row, got %d", len(rows))
	}
	row := rows[0]
	if row.Action != "admin.registration.create" || row.Outcome != "success" || row.FailureReason != "" {
		t.Fatalf("unexpected success row: action=%q outcome=%q reason=%q", row.Action, row.Outcome, row.FailureReason)
	}
	if row.TargetType != "system_admin" || row.TargetID != admin.ID {
		t.Fatalf("audit target must be the new account: type=%q id=%d want id=%d", row.TargetType, row.TargetID, admin.ID)
	}
	if row.RequestIP != ip || row.Actor != "system:super-admin-key" {
		t.Fatalf("unexpected actor/ip: actor=%q ip=%q", row.Actor, row.RequestIP)
	}
	if row.ActorKeyHash != systemService.HashActorKey(ph110SuperAdminKey) || len(row.ActorKeyHash) != 16 {
		t.Fatalf("actor key hash must be the 16-char sha256 fingerprint, got %q", row.ActorKeyHash)
	}
	if strings.Contains(fmt.Sprintf("%+v", row), ph110SuperAdminKey) {
		t.Fatal("the audit row must never contain the super-admin key")
	}
	t.Logf("B: %+v", row)
}

// C: an invalid key is rejected with the existing response and audited without a target or the key.
func Test_T_PH1_10c_InvalidKeyWritesAuditRow(t *testing.T) {
	env := newPH110Env(t)
	const ip = "10.30.30.1"
	const badKey = "ph110-wrong-key"
	w := env.register(ip, badKey, "c@example.com")
	// Existing behaviour (unchanged): HTTP 200 with a non-zero business code and this message.
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Unauthorized: invalid admin key") {
		t.Fatalf("invalid key must keep the existing rejection: status=%d body=%s", w.Code, w.Body.String())
	}
	if env.adminCount("c@example.com") != 0 {
		t.Fatal("an invalid key must not create an account")
	}
	rows := env.auditRowsByReason("invalid_super_admin_key")
	if len(rows) != 1 {
		t.Fatalf("want exactly 1 invalid_super_admin_key row, got %d", len(rows))
	}
	row := rows[0]
	if row.Outcome != "failure" || row.TargetID != 0 || row.TargetType != "" {
		t.Fatalf("unexpected failure row: outcome=%q target_id=%d target_type=%q", row.Outcome, row.TargetID, row.TargetType)
	}
	if row.RequestIP != ip || row.Actor != "system:super-admin-key" {
		t.Fatalf("unexpected actor/ip: actor=%q ip=%q", row.Actor, row.RequestIP)
	}
	blob, err := json.Marshal(row)
	if err != nil {
		t.Fatalf("marshal audit row: %v", err)
	}
	// A8: the credential never lands in the table; only a truncated hash does.
	if strings.Contains(string(blob), badKey) || strings.Contains(string(blob), ph110SuperAdminKey) {
		t.Fatalf("audit row leaked a key: %s", blob)
	}
	if row.ActorKeyHash != systemService.HashActorKey(badKey) || len(row.ActorKeyHash) != 16 {
		t.Fatalf("actor key hash must be a 16-char sha256 fingerprint, got %q", row.ActorKeyHash)
	}
	t.Logf("C: invalid key body=%s row=%s", w.Body.String(), blob)
}

// D: the rate-limited attempt itself is audited (the service never runs for it).
func Test_T_PH1_10d_RateLimitedAttemptWritesAuditRow(t *testing.T) {
	env := newPH110Env(t)
	const ip = "10.30.40.1"
	var last *httptest.ResponseRecorder
	for i := 1; i <= 6; i++ {
		last = env.register(ip, ph110SuperAdminKey, fmt.Sprintf("d%d@example.com", i))
		if i < 6 && last.Code != http.StatusOK {
			t.Fatalf("registration %d must be accepted: status=%d body=%s", i, last.Code, last.Body.String())
		}
	}
	if last.Code != http.StatusTooManyRequests {
		t.Fatalf("6th registration must be rate limited: want 429, got %d", last.Code)
	}
	rows := env.auditRowsByReason("rate_limited")
	if len(rows) != 1 {
		t.Fatalf("want exactly 1 rate_limited row, got %d", len(rows))
	}
	row := rows[0]
	if row.Outcome != "failure" || row.TargetID != 0 || row.RequestIP != ip {
		t.Fatalf("unexpected rate_limited row: outcome=%q target_id=%d ip=%q", row.Outcome, row.TargetID, row.RequestIP)
	}
	t.Logf("D: 6th status=%d body=%s row=%+v", last.Code, last.Body.String(), row)
}

// ---------------------------------------------------------------------------
// T-PH1-13: a password change (admin, agent, customer) rotates the credential
// AND revokes every session minted before it, in one transaction.
// ---------------------------------------------------------------------------

const (
	ph113AdminOld = "ph113-admin-old"
	ph113AdminNew = "ph113-admin-new"
)

type ph113Env struct {
	t        *testing.T
	r        *gin.Engine
	db       *gorm.DB
	adminX   systemModel.SysAdminProfile
	adminY   systemModel.SysAdminProfile
	agent    dxapiModel.DxAgentProfile
	customer bxapiModel.BxsUserProfile
}

// newPH113Env mounts the REAL ChangePassword handlers behind the REAL domain guards, so the
// revocation is proved end to end: token -> guard -> handler -> service -> guard.
func newPH113Env(t *testing.T) *ph113Env {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(
		&systemModel.SysAdminProfile{}, &dxapiModel.DxAgentProfile{},
		&bxapiModel.BxsUserProfile{}, &systemModel.SysAccountAuditRecord{},
	); err != nil {
		t.Fatalf("migrate identity models: %v", err)
	}
	prevDB, prevConfig, prevCache, prevLog := global.GVA_DB, global.GVA_CONFIG, global.BlackCache, global.GVA_LOG
	global.GVA_DB = db
	global.BlackCache = local_cache.NewCache()
	if global.GVA_LOG == nil {
		global.GVA_LOG = zap.NewNop()
	}
	cfg := config.Server{}
	cfg.System.Env = "local"
	cfg.JWT.SigningKey = "ph113-admin-signing-key-32-bytes"
	cfg.JWT.AgentSigningKey = "ph113-agent-signing-key-32-byte"
	cfg.JWT.CustomerSigningKey = "ph113-customer-signing-key-32-b"
	cfg.JWT.Issuer = "tayara-ph113"
	cfg.JWT.ExpiresTime = "1h"
	cfg.JWT.BufferTime = "1h"
	global.GVA_CONFIG = cfg
	t.Cleanup(func() {
		global.GVA_DB = prevDB
		global.GVA_CONFIG = prevConfig
		global.BlackCache = prevCache
		global.GVA_LOG = prevLog
	})

	env := &ph113Env{t: t, db: db}
	env.adminX = systemModel.SysAdminProfile{Username: "x-admin", Email: "x@example.com", Password: utils.BcryptHash(ph113AdminOld)}
	env.adminY = systemModel.SysAdminProfile{Username: "y-admin", Email: "y@example.com", Password: utils.BcryptHash("ph113-y-old")}
	env.agent = dxapiModel.DxAgentProfile{
		CompanyName: "ph113-agent", BusinessEmail: "agent@example.com", Status: "active",
		Password: utils.BcryptHash("ph113-agent-old"),
	}
	env.customer = bxapiModel.BxsUserProfile{
		FullName: "Ph Thirteen", Username: "ph113-user", Email: "user@example.com",
		Password: utils.BcryptHash("ph113-user-old"), Status: "active",
	}
	for _, row := range []interface{}{&env.adminX, &env.adminY, &env.agent, &env.customer} {
		if err := db.Create(row).Error; err != nil {
			t.Fatalf("seed identity: %v", err)
		}
	}

	gin.SetMode(gin.TestMode)
	env.r = gin.New()
	ok := func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"ok": true}) }
	env.r.POST("/admin/change-password", middleware.SystemJWTAuth(), systemApi.SysAdminProfileApi{}.ChangePassword)
	env.r.POST("/agent/change-password", middleware.ManageJWTAuth(), dxapiApi.AgentApi{}.ChangePassword)
	env.r.POST("/user/change-password", middleware.BxDomainJWTAuth(), bxapiApi.UserApi{}.ChangePassword)
	env.r.GET("/admin/ping", middleware.SystemJWTAuth(), ok)
	env.r.GET("/agent/ping", middleware.ManageJWTAuth(), ok)
	env.r.GET("/user/ping", middleware.BxDomainJWTAuth(), ok)
	return env
}

func (e *ph113Env) do(method, route, header, token, body, ip string) *httptest.ResponseRecorder {
	e.t.Helper()
	w := httptest.NewRecorder()
	var reader *strings.Reader
	if body == "" {
		reader = strings.NewReader("")
	} else {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, route, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set(header, token)
	}
	req.RemoteAddr = ip + ":45678"
	e.r.ServeHTTP(w, req)
	return w
}

func (e *ph113Env) adminToken(t *testing.T, admin systemModel.SysAdminProfile) string {
	t.Helper()
	token, _, err := utils.LoginTokenWithAuthority(&admin, constants.AuthoritySystem)
	if err != nil {
		t.Fatalf("mint admin token: %v", err)
	}
	return token
}

func (e *ph113Env) agentToken(t *testing.T, agent dxapiModel.DxAgentProfile) string {
	t.Helper()
	token, _, err := utils.LoginAgentToken(ph19AgentLogin{agent: agent})
	if err != nil {
		t.Fatalf("mint agent token: %v", err)
	}
	return token
}

func (e *ph113Env) customerToken(t *testing.T, customer bxapiModel.BxsUserProfile) string {
	t.Helper()
	token, _, err := utils.LoginCustomerToken(&customer)
	if err != nil {
		t.Fatalf("mint customer token: %v", err)
	}
	return token
}

func (e *ph113Env) auditRows(action string) []systemModel.SysAccountAuditRecord {
	e.t.Helper()
	var rows []systemModel.SysAccountAuditRecord
	if err := e.db.Where("action = ?", action).Order("id asc").Find(&rows).Error; err != nil {
		e.t.Fatalf("read audit rows for %q: %v", action, err)
	}
	return rows
}

func (e *ph113Env) changeAdminPassword(header, token, oldPass, newPass, ip string) *httptest.ResponseRecorder {
	e.t.Helper()
	return e.do(http.MethodPost, "/admin/change-password", header, token,
		fmt.Sprintf(`{"oldPassword":%q,"newPassword":%q}`, oldPass, newPass), ip)
}

// A: the admin's pre-change token is dead on the next request, with PH1-9's message.
func Test_T_PH1_13a_AdminOldSessionRejected(t *testing.T) {
	env := newPH113Env(t)
	const ip = "10.40.10.1"
	t1 := env.adminToken(t, env.adminX)
	if w := env.do(http.MethodGet, "/admin/ping", "S-token", t1, "", ip); w.Code != http.StatusOK {
		t.Fatalf("token must work before the change: %d", w.Code)
	}
	w := env.changeAdminPassword("S-token", t1, ph113AdminOld, ph113AdminNew, ip)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"code":0`) {
		t.Fatalf("change-password must succeed: status=%d body=%s", w.Code, w.Body.String())
	}
	w = env.do(http.MethodGet, "/admin/ping", "S-token", t1, "", ip)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("old admin session must be rejected after the change: want 401, got %d body=%s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "session expired, please log in again") {
		t.Fatalf("revoked session must carry the PH1-9 message: %s", w.Body.String())
	}
	t.Logf("A: change body=%s, revoked session: status=%d body=%s", `{"code":0}`, w.Code, w.Body.String())
}

// B: logging in with the NEW password yields a token that works.
func Test_T_PH1_13b_AdminNewSessionWorks(t *testing.T) {
	env := newPH113Env(t)
	const ip = "10.40.20.1"
	t1 := env.adminToken(t, env.adminX)
	if w := env.changeAdminPassword("S-token", t1, ph113AdminOld, ph113AdminNew, ip); w.Code != http.StatusOK {
		t.Fatalf("change-password must succeed: %d %s", w.Code, w.Body.String())
	}
	// The real login path: verify the new password against the stored hash, then mint.
	user, err := (&systemService.SysAdminProfileServices{}).Login(systemReq.SysLoginReq{
		Email: env.adminX.Email, Password: ph113AdminNew,
	})
	if err != nil {
		t.Fatalf("login with the new password must succeed: %v", err)
	}
	t2, _, err := utils.LoginTokenWithAuthority(user, constants.AuthoritySystem)
	if err != nil {
		t.Fatalf("mint post-change token: %v", err)
	}
	if w := env.do(http.MethodGet, "/admin/ping", "S-token", t2, "", ip); w.Code != http.StatusOK {
		t.Fatalf("fresh admin session must work: want 200, got %d body=%s", w.Code, w.Body.String())
	}
	t.Log("B: login with the new password issues a working session")
}

// C: the agent and customer domains behave the same way.
func Test_T_PH1_13c_AgentAndCustomerOldSessionsRejected(t *testing.T) {
	env := newPH113Env(t)

	// --- agent (A-token) ---
	const agentIP = "10.40.30.1"
	agentTok := env.agentToken(t, env.agent)
	if w := env.do(http.MethodGet, "/agent/ping", "A-token", agentTok, "", agentIP); w.Code != http.StatusOK {
		t.Fatalf("agent token must work before the change: %d", w.Code)
	}
	w := env.do(http.MethodPost, "/agent/change-password", "A-token", agentTok,
		`{"oldPassword":"ph113-agent-old","newPassword":"ph113-agent-new"}`, agentIP)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"code":0`) {
		t.Fatalf("agent change-password must succeed: status=%d body=%s", w.Code, w.Body.String())
	}
	w = env.do(http.MethodGet, "/agent/ping", "A-token", agentTok, "", agentIP)
	if w.Code != http.StatusUnauthorized || !strings.Contains(w.Body.String(), "session expired, please log in again") {
		t.Fatalf("old agent session must be rejected: want 401, got %d body=%s", w.Code, w.Body.String())
	}
	var agent dxapiModel.DxAgentProfile
	if err := env.db.First(&agent, env.agent.ID).Error; err != nil {
		t.Fatalf("reload agent: %v", err)
	}
	if !utils.BcryptCheck("ph113-agent-new", agent.Password) {
		t.Fatal("agent password was not rotated")
	}
	if w := env.do(http.MethodGet, "/agent/ping", "A-token", env.agentToken(t, agent), "", agentIP); w.Code != http.StatusOK {
		t.Fatalf("fresh agent session must work: want 200, got %d", w.Code)
	}

	// --- customer (X-token) ---
	const custIP = "10.40.30.2"
	custTok := env.customerToken(t, env.customer)
	if w := env.do(http.MethodGet, "/user/ping", "X-token", custTok, "", custIP); w.Code != http.StatusOK {
		t.Fatalf("customer token must work before the change: %d", w.Code)
	}
	w = env.do(http.MethodPost, "/user/change-password", "X-token", custTok,
		`{"oldPassword":"ph113-user-old","newPassword":"ph113-user-new"}`, custIP)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"code":0`) {
		t.Fatalf("customer change-password must succeed: status=%d body=%s", w.Code, w.Body.String())
	}
	w = env.do(http.MethodGet, "/user/ping", "X-token", custTok, "", custIP)
	if w.Code != http.StatusUnauthorized || !strings.Contains(w.Body.String(), "session expired, please log in again") {
		t.Fatalf("old customer session must be rejected: want 401, got %d body=%s", w.Code, w.Body.String())
	}
	var customer bxapiModel.BxsUserProfile
	if err := env.db.First(&customer, env.customer.ID).Error; err != nil {
		t.Fatalf("reload customer: %v", err)
	}
	if !utils.BcryptCheck("ph113-user-new", customer.Password) {
		t.Fatal("customer password was not rotated")
	}
	if w := env.do(http.MethodGet, "/user/ping", "X-token", env.customerToken(t, customer), "", custIP); w.Code != http.StatusOK {
		t.Fatalf("fresh customer session must work: want 200, got %d", w.Code)
	}

	// --- audit rows, one per domain ---
	agentRows := env.auditRows("agent.password.change")
	if len(agentRows) != 1 || agentRows[0].Outcome != "success" || agentRows[0].TargetID != env.agent.ID ||
		agentRows[0].TargetType != "agent" || agentRows[0].Actor != fmt.Sprintf("self:%d", env.agent.ID) {
		t.Fatalf("unexpected agent audit rows: %+v", agentRows)
	}
	custRows := env.auditRows("customer.password.change")
	if len(custRows) != 1 || custRows[0].Outcome != "success" || custRows[0].TargetID != env.customer.ID ||
		custRows[0].TargetType != "customer" || custRows[0].Actor != fmt.Sprintf("self:%d", env.customer.ID) {
		t.Fatalf("unexpected customer audit rows: %+v", custRows)
	}
	t.Logf("C: agent row=%+v customer row=%+v", agentRows[0], custRows[0])
}

// D: a wrong old password is rejected and revokes nothing (no DoS primitive) — but it is audited.
func Test_T_PH1_13d_WrongOldPasswordDoesNotRevoke(t *testing.T) {
	env := newPH113Env(t)
	const ip = "10.40.40.1"
	t1 := env.adminToken(t, env.adminX)
	if w := env.do(http.MethodGet, "/admin/ping", "S-token", t1, "", ip); w.Code != http.StatusOK {
		t.Fatalf("token must work before the attempt: %d", w.Code)
	}
	w := env.changeAdminPassword("S-token", t1, "not-the-old-password", ph113AdminNew, ip)
	// Existing behaviour (unchanged): HTTP 200 with the business error code and message.
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "original password error") {
		t.Fatalf("wrong old password must be rejected: status=%d body=%s", w.Code, w.Body.String())
	}
	if w := env.do(http.MethodGet, "/admin/ping", "S-token", t1, "", ip); w.Code != http.StatusOK {
		t.Fatalf("a failed change must NOT revoke the session: want 200, got %d body=%s", w.Code, w.Body.String())
	}
	var admin systemModel.SysAdminProfile
	if err := env.db.First(&admin, env.adminX.ID).Error; err != nil {
		t.Fatalf("reload admin: %v", err)
	}
	if admin.SessionEpoch != 0 {
		t.Fatalf("a failed change must not bump the session epoch, got %d", admin.SessionEpoch)
	}
	rows := env.auditRows("admin.password.change")
	if len(rows) != 1 || rows[0].Outcome != "failure" || rows[0].FailureReason != "invalid_old_password" ||
		rows[0].TargetID != env.adminX.ID || rows[0].RequestIP != ip {
		t.Fatalf("wrong old password must write one invalid_old_password failure row: %+v", rows)
	}
	if n := len(env.auditRowsByOutcome("admin.password.change", "success")); n != 0 {
		t.Fatalf("a failed change must not write a success row, got %d", n)
	}
	t.Logf("D: body=%s, session still valid, epoch=%d, row=%+v", w.Body.String(), admin.SessionEpoch, rows[0])
}

func (e *ph113Env) auditRowsByOutcome(action, outcome string) []systemModel.SysAccountAuditRecord {
	e.t.Helper()
	var rows []systemModel.SysAccountAuditRecord
	if err := e.db.Where("action = ? AND outcome = ?", action, outcome).Find(&rows).Error; err != nil {
		e.t.Fatalf("read audit rows: %v", err)
	}
	return rows
}

// E: changing X's password leaves every other account's session alone.
func Test_T_PH1_13e_OtherUsersUnaffected(t *testing.T) {
	env := newPH113Env(t)
	const ip = "10.40.50.1"
	x1 := env.adminToken(t, env.adminX)
	y1 := env.adminToken(t, env.adminY)
	if w := env.do(http.MethodGet, "/admin/ping", "S-token", y1, "", ip); w.Code != http.StatusOK {
		t.Fatalf("Y's token must work before the change: %d", w.Code)
	}
	if w := env.changeAdminPassword("S-token", x1, ph113AdminOld, ph113AdminNew, ip); w.Code != http.StatusOK {
		t.Fatalf("change-password must succeed: %d %s", w.Code, w.Body.String())
	}
	if w := env.do(http.MethodGet, "/admin/ping", "S-token", x1, "", ip); w.Code != http.StatusUnauthorized {
		t.Fatalf("X's old session must be revoked: want 401, got %d", w.Code)
	}
	if w := env.do(http.MethodGet, "/admin/ping", "S-token", y1, "", ip); w.Code != http.StatusOK {
		t.Fatalf("Y's session must survive X's password change: want 200, got %d body=%s", w.Code, w.Body.String())
	}
	var y systemModel.SysAdminProfile
	if err := env.db.First(&y, env.adminY.ID).Error; err != nil {
		t.Fatalf("reload Y: %v", err)
	}
	if y.SessionEpoch != 0 {
		t.Fatalf("Y's epoch must not move, got %d", y.SessionEpoch)
	}
	rows := env.auditRows("admin.password.change")
	if len(rows) != 1 || rows[0].TargetID != env.adminX.ID || rows[0].Outcome != "success" ||
		rows[0].RequestIP != ip || rows[0].TargetType != "system_admin" ||
		rows[0].Actor != fmt.Sprintf("self:%d", env.adminX.ID) {
		t.Fatalf("success row must name X only: %+v", rows)
	}
	t.Logf("E: X revoked, Y unaffected, row=%+v", rows[0])
}

// ---------------------------------------------------------------------------
// T-PH1-11: a login for an unknown account costs the same as a login for a
// known account with a wrong password, so response time cannot enumerate.
// ---------------------------------------------------------------------------

const (
	ph111CustomerUser  = "ph111-user"
	ph111CustomerPass  = "ph111-right-pass"
	ph111CustomerEmail = "ph111-user@example.com"
	ph111AgentEmail    = "ph111-agent@example.com"
	ph111AgentPass     = "ph111-agent-right"
)

type ph111Env struct {
	t  *testing.T
	r  *gin.Engine
	db *gorm.DB
}

func newPH111Env(t *testing.T) *ph111Env {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(&bxapiModel.BxsUserProfile{}, &dxapiModel.DxAgentProfile{}); err != nil {
		t.Fatalf("migrate identity models: %v", err)
	}
	prevDB, prevConfig, prevCache, prevLog := global.GVA_DB, global.GVA_CONFIG, global.BlackCache, global.GVA_LOG
	global.GVA_DB = db
	global.BlackCache = local_cache.NewCache()
	if global.GVA_LOG == nil {
		global.GVA_LOG = zap.NewNop()
	}
	cfg := config.Server{}
	cfg.System.Env = "local"
	cfg.JWT.SigningKey = "ph111-admin-signing-key-32-bytes"
	cfg.JWT.AgentSigningKey = "ph111-agent-signing-key-32-byte"
	cfg.JWT.CustomerSigningKey = "ph111-customer-signing-key-32-b"
	cfg.JWT.Issuer = "tayara-ph111"
	cfg.JWT.ExpiresTime = "1h"
	cfg.JWT.BufferTime = "1h"
	global.GVA_CONFIG = cfg
	t.Cleanup(func() {
		global.GVA_DB = prevDB
		global.GVA_CONFIG = prevConfig
		global.BlackCache = prevCache
		global.GVA_LOG = prevLog
	})

	customer := bxapiModel.BxsUserProfile{
		FullName: "Ph Eleven", Username: ph111CustomerUser, Email: ph111CustomerEmail,
		Password: utils.BcryptHash(ph111CustomerPass), Status: "active",
	}
	if err := db.Create(&customer).Error; err != nil {
		t.Fatalf("seed customer: %v", err)
	}
	agent := dxapiModel.DxAgentProfile{
		CompanyName: "ph111-agent", BusinessEmail: ph111AgentEmail, Status: "active",
		Password: utils.BcryptHash(ph111AgentPass),
	}
	if err := db.Create(&agent).Error; err != nil {
		t.Fatalf("seed agent: %v", err)
	}

	gin.SetMode(gin.TestMode)
	env := &ph111Env{t: t, db: db, r: gin.New()}
	env.r.POST("/user/login", bxapiApi.UserApi{}.Login)
	env.r.POST("/agent/login", dxapiApi.AgentApi{}.Login)
	return env
}

func (e *ph111Env) post(route, body string) *httptest.ResponseRecorder {
	e.t.Helper()
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, route, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "10.50.0.1:45678"
	e.r.ServeHTTP(w, req)
	return w
}

// sampleTimes measures n sequential requests and returns the per-request wall clock.
func (e *ph111Env) sampleTimes(route, body string, n int) []time.Duration {
	e.t.Helper()
	samples := make([]time.Duration, 0, n)
	for i := 0; i < n; i++ {
		start := time.Now()
		e.post(route, body)
		samples = append(samples, time.Since(start))
	}
	return samples
}

func ph111Quantile(samples []time.Duration, q float64) time.Duration {
	if len(samples) == 0 {
		return 0
	}
	sorted := append([]time.Duration(nil), samples...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	idx := int(q * float64(len(sorted)-1))
	return sorted[idx]
}

// T-PH1-11a/b compare the timing of an unknown account with a known account + wrong password.
// 50 samples each; tolerances are 10ms on the median and 30ms on p95 — one bcrypt cost-10
// comparison dominates both paths here (~60ms), so a real difference (missing the bcrypt at
// all) shows up as tens of milliseconds, well beyond the tolerance, while scheduler jitter on
// an idle machine stays in the low single-digit milliseconds.
func ph111CompareTimings(t *testing.T, env *ph111Env, route, missingBody, wrongBody, label string) {
	t.Helper()
	if testing.Short() {
		t.Skip("timing test skipped in -short mode (run the full suite: go test -run T_PH1_11)")
	}
	const n = 50
	// Warm up: first sqlite query and first bcrypt per path, so the samples measure steady state.
	for i := 0; i < 3; i++ {
		env.post(route, missingBody)
		env.post(route, wrongBody)
	}
	missing := env.sampleTimes(route, missingBody, n)
	wrong := env.sampleTimes(route, wrongBody, n)

	missMedian, wrongMedian := ph111Quantile(missing, 0.5), ph111Quantile(wrong, 0.5)
	missP95, wrongP95 := ph111Quantile(missing, 0.95), ph111Quantile(wrong, 0.95)
	medianDiff := missMedian - wrongMedian
	if medianDiff < 0 {
		medianDiff = -medianDiff
	}
	p95Diff := missP95 - wrongP95
	if p95Diff < 0 {
		p95Diff = -p95Diff
	}
	t.Logf("%s: missing median=%v p95=%v | wrong-password median=%v p95=%v | diff median=%v p95=%v",
		label, missMedian, missP95, wrongMedian, wrongP95, medianDiff, p95Diff)
	if medianDiff >= 10*time.Millisecond {
		t.Fatalf("%s: median timing differs by %v (tolerance 10ms): unknown accounts are enumerable", label, medianDiff)
	}
	if p95Diff >= 30*time.Millisecond {
		t.Fatalf("%s: p95 timing differs by %v (tolerance 30ms): unknown accounts are enumerable", label, p95Diff)
	}
}

func Test_T_PH1_11a_CustomerLoginTimingUniform(t *testing.T) {
	env := newPH111Env(t)
	ph111CompareTimings(t, env, "/user/login",
		`{"username":"nonexistent-ph111@example.com","password":"whatever"}`,
		fmt.Sprintf(`{"username":%q,"password":"definitely-wrong"}`, ph111CustomerUser),
		"customer")
}

func Test_T_PH1_11b_AgentLoginTimingUniform(t *testing.T) {
	env := newPH111Env(t)
	ph111CompareTimings(t, env, "/agent/login",
		`{"businessEmail":"nonexistent-ph111@example.com","password":"whatever"}`,
		fmt.Sprintf(`{"businessEmail":%q,"password":"definitely-wrong"}`, ph111AgentEmail),
		"agent")
}

// T-PH1-11c: the two rejections must be byte-identical, so the body itself carries no oracle.
func Test_T_PH1_11c_LoginErrorBodiesIdentical(t *testing.T) {
	env := newPH111Env(t)
	cases := []struct {
		name, route, missing, wrong string
	}{
		{"customer", "/user/login",
			`{"username":"nonexistent-ph111@example.com","password":"whatever"}`,
			fmt.Sprintf(`{"username":%q,"password":"definitely-wrong"}`, ph111CustomerUser)},
		{"agent", "/agent/login",
			`{"businessEmail":"nonexistent-ph111@example.com","password":"whatever"}`,
			fmt.Sprintf(`{"businessEmail":%q,"password":"definitely-wrong"}`, ph111AgentEmail)},
	}
	for _, tc := range cases {
		miss := env.post(tc.route, tc.missing)
		wrong := env.post(tc.route, tc.wrong)
		if miss.Code != wrong.Code {
			t.Fatalf("%s: status differs: missing=%d wrong=%d", tc.name, miss.Code, wrong.Code)
		}
		if miss.Body.String() != wrong.Body.String() {
			t.Fatalf("%s: body differs:\n missing=%s\n wrong  =%s", tc.name, miss.Body.String(), wrong.Body.String())
		}
		if strings.Contains(strings.ToLower(miss.Body.String()), "not found") ||
			strings.Contains(strings.ToLower(miss.Body.String()), "does not exist") {
			t.Fatalf("%s: rejection must not disclose account existence: %s", tc.name, miss.Body.String())
		}
		t.Logf("%s: both paths -> status=%d body=%s", tc.name, miss.Code, miss.Body.String())
	}
}

// T-PH1-11d: the dummy hash is real, sits at the codebase's current cost, and actually costs
// bcrypt time. This is a unit-level proof (the indirect half of "the dummy check runs").
func Test_T_PH1_11d_DummyBcryptIsRealAndCurrent(t *testing.T) {
	const dummyPassword = "dummy-password-for-timing-equalization"
	if !utils.BcryptCheck(dummyPassword, utils.DummyPasswordHash) {
		t.Fatal("DummyPasswordHash must be a valid bcrypt hash of its documented password")
	}
	wantCost, err := bcrypt.Cost([]byte(utils.BcryptHash("cost-probe")))
	if err != nil {
		t.Fatalf("cost of a fresh BcryptHash: %v", err)
	}
	gotCost, err := bcrypt.Cost([]byte(utils.DummyPasswordHash))
	if err != nil {
		t.Fatalf("dummy hash is not parseable bcrypt (a real check would return instantly): %v", err)
	}
	if gotCost != wantCost {
		t.Fatalf("dummy hash cost %d != current BcryptHash cost %d: the timing would differ", gotCost, wantCost)
	}
	start := time.Now()
	utils.BurnPasswordCheck("any-submitted-password")
	elapsed := time.Since(start)
	if elapsed < time.Millisecond {
		t.Fatalf("BurnPasswordCheck returned in %v: it is not doing a real bcrypt comparison", elapsed)
	}
	t.Logf("D: dummy hash cost=%d (current BcryptHash cost=%d), one burn took %v, verifies=%v",
		gotCost, wantCost, elapsed, utils.BcryptCheck(dummyPassword, utils.DummyPasswordHash))
}

// --- PH1-12: Phase 1 conformance suite (T-01..T-06) -----------------------------------------
//
// The plan's §8 matrix asserted at the HTTP boundary. Every request below goes through the real
// gin engine, the real domain guards (PH1-2) and the real handlers: nothing is mocked and no
// principal is injected into the context. Identity rows are seeded through the DB — the admin
// registration endpoint is rate-limited by PH1-10 and agent/customer registration needs catalog
// fixtures — but every token is minted by calling the real login endpoint and asserting success,
// never constructed by hand.

const (
	ph112CustomerAPass = "ph112-customer-a-pass"
	ph112CustomerBPass = "ph112-customer-b-pass"
	ph112AgentAPass    = "ph112-agent-a-pass"
	ph112AgentBPass    = "ph112-agent-b-pass"
	ph112AdminPass     = "ph112-admin-pass"

	ph112AgentLicense  = "LIC-PH112-554433"
	ph112AgentPassport = "PH112P998877"
)

type ph112Env struct {
	t  *testing.T
	r  *gin.Engine
	db *gorm.DB

	customerA, customerB bxapiModel.BxsUserProfile
	agentA, agentB       dxapiModel.DxAgentProfile
	admin                systemModel.SysAdminProfile

	// bookingA is owned by customerA and assigned to agentA; bookingB by customerB/agentB.
	bookingA bookingModel.Booking
	bookingB bookingModel.Booking

	customerAToken, customerBToken string
	agentAToken, agentBToken       string
	adminToken                     string
}

// newPH112Env builds one sqlite-backed server with the real guards and the real routers mounted
// on their production groups (public credit + customer + agent + admin), then logs each
// fixture in through the real login endpoint.
func newPH112Env(t *testing.T) *ph112Env {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := db.AutoMigrate(
		&systemModel.SysAdminProfile{}, &bxapiModel.BxsUserProfile{}, &dxapiModel.DxAgentProfile{},
		&bookingModel.Booking{}, &bookingModel.BookingTraveler{}, &bookingModel.BookingOffer{},
		&bookingModel.BookingDocument{}, &bookingModel.BookingStatusHistory{}, &engageModel.Review{},
	); err != nil {
		t.Fatalf("migrate models: %v", err)
	}
	// The public agent-detail aggregation reads catalog_package and base_country; only the
	// columns those read paths touch are needed for the projection proof.
	if err := db.Exec("CREATE TABLE IF NOT EXISTS catalog_package (id integer primary key, package_code text, agent_id integer, name text, cover_image_url text, category text, days_duration integer, display_price integer, discount_percent integer, available_seats integer, next_departure_date datetime, status text, destination_country_id integer, approved_at datetime, created_at datetime, updated_at datetime, deleted_at datetime)").Error; err != nil {
		t.Fatalf("create catalog_package: %v", err)
	}
	if err := db.Exec("CREATE TABLE IF NOT EXISTS base_country (id integer primary key, name_en text, deleted_at datetime)").Error; err != nil {
		t.Fatalf("create base_country: %v", err)
	}

	prevDB, prevConfig, prevCache, prevLog := global.GVA_DB, global.GVA_CONFIG, global.BlackCache, global.GVA_LOG
	global.GVA_DB = db
	global.BlackCache = local_cache.NewCache()
	if global.GVA_LOG == nil {
		global.GVA_LOG = zap.NewNop()
	}
	cfg := config.Server{}
	cfg.System.Env = "local"
	cfg.JWT.SigningKey = "ph112-admin-signing-key-32-bytes!"
	cfg.JWT.AgentSigningKey = "ph112-agent-signing-key-32-bytes!"
	cfg.JWT.CustomerSigningKey = "ph112-customer-signing-key-32-byt"
	cfg.JWT.Issuer = "tayara-ph112"
	cfg.JWT.ExpiresTime = "1h"
	cfg.JWT.BufferTime = "1h"
	global.GVA_CONFIG = cfg
	t.Cleanup(func() {
		global.GVA_DB = prevDB
		global.GVA_CONFIG = prevConfig
		global.BlackCache = prevCache
		global.GVA_LOG = prevLog
	})

	env := &ph112Env{t: t, db: db}
	env.admin = systemModel.SysAdminProfile{
		Username: "ph112-admin", Email: "ph112-admin@example.com", Password: utils.BcryptHash(ph112AdminPass),
	}
	if err := db.Create(&env.admin).Error; err != nil {
		t.Fatalf("seed admin: %v", err)
	}
	env.customerA = bxapiModel.BxsUserProfile{
		FullName: "Ph Twelve A", Username: "ph112-customer-a", Email: "ph112-customer-a@example.com",
		Password: utils.BcryptHash(ph112CustomerAPass), Status: "active",
	}
	env.customerB = bxapiModel.BxsUserProfile{
		FullName: "Ph Twelve B", Username: "ph112-customer-b", Email: "ph112-customer-b@example.com",
		Password: utils.BcryptHash(ph112CustomerBPass), Status: "active",
	}
	if err := db.Create(&env.customerA).Error; err != nil {
		t.Fatalf("seed customer A: %v", err)
	}
	if err := db.Create(&env.customerB).Error; err != nil {
		t.Fatalf("seed customer B: %v", err)
	}
	// Two vendors with different scopes: their commercial terms and licence differ, so a
	// leaked field is attributable to one of them in the body-level assertions.
	env.agentA = dxapiModel.DxAgentProfile{
		CompanyName: "Ph Twelve Vendor A", BusinessEmail: "ph112-vendor-a@example.com",
		Phone: "+971500000011", City: "Dubai", Country: "AE", Status: "active",
		LicenseNumber: ph112AgentLicense, CommissionPercent: 1234, SLAHours: 5,
		Password: utils.BcryptHash(ph112AgentAPass),
	}
	env.agentB = dxapiModel.DxAgentProfile{
		CompanyName: "Ph Twelve Vendor B", BusinessEmail: "ph112-vendor-b@example.com",
		Phone: "+971500000022", City: "Abu Dhabi", Country: "AE", Status: "active",
		LicenseNumber: "LIC-PH112-998877", CommissionPercent: 2345, SLAHours: 7,
		Password: utils.BcryptHash(ph112AgentBPass),
	}
	if err := db.Create(&env.agentA).Error; err != nil {
		t.Fatalf("seed agent A: %v", err)
	}
	if err := db.Create(&env.agentB).Error; err != nil {
		t.Fatalf("seed agent B: %v", err)
	}

	env.bookingA = bookingModel.Booking{
		BookingCode: "PH112-BK-A", UserID: env.customerA.ID, AgentID: env.agentA.ID,
		BookingStatus: "requested", PaymentStatus: "pending", KYCStatus: "not_submitted",
		Currency: "AED", TravelerCount: 1,
	}
	env.bookingB = bookingModel.Booking{
		BookingCode: "PH112-BK-B", UserID: env.customerB.ID, AgentID: env.agentB.ID,
		BookingStatus: "requested", PaymentStatus: "pending", KYCStatus: "not_submitted",
		Currency: "AED", TravelerCount: 1,
	}
	if err := db.Create(&env.bookingA).Error; err != nil {
		t.Fatalf("seed booking A: %v", err)
	}
	if err := db.Create(&env.bookingB).Error; err != nil {
		t.Fatalf("seed booking B: %v", err)
	}
	dob := time.Date(1988, 7, 4, 0, 0, 0, 0, time.UTC)
	if err := db.Create(&bookingModel.BookingTraveler{
		BookingID: env.bookingA.ID, IsBooker: true, FullName: "Traveler Twelve A", DOB: &dob,
		PassportNumber: ph112AgentPassport, Email: "ph112-traveler-a@example.com",
		Phone: "+971500000033", DocStatus: "not_submitted",
	}).Error; err != nil {
		t.Fatalf("seed traveler: %v", err)
	}

	gin.SetMode(gin.TestMode)
	r := gin.New()
	public := r.Group("")
	bx := r.Group("")
	bx.Use(middleware.BxDomainJWTAuth())
	manage := r.Group("")
	manage.Use(middleware.ManageJWTAuth())
	system := r.Group("")
	system.Use(middleware.SystemJWTAuth())

	// The real routers on their production groups (initialize/router_biz.go).
	systemRouter.SysAdminProfileRouter{}.InitSysAdminProfileRouter(public, system)
	bxapiRouter.UserRouter{}.InitUserRouter(public, bx, system)
	dxapiRouter.AgentRouter{}.InitAgentRouter(public, manage, system)
	bookingrouter.BookingRouter{}.InitBookingRouter(public, bx, manage, system)
	paymentrouter.PaymentRouter{}.InitPaymentRouter(public, bx, manage, system)
	bxapiRouter.AgentDetailRouter{}.InitAgentDetailRouter(public)
	env.r = r

	env.customerAToken = env.login("/api/v1/user/login",
		fmt.Sprintf(`{"username":%q,"password":%q}`, env.customerA.Username, ph112CustomerAPass))
	env.customerBToken = env.login("/api/v1/user/login",
		fmt.Sprintf(`{"username":%q,"password":%q}`, env.customerB.Username, ph112CustomerBPass))
	env.agentAToken = env.login("/api/v1/agent/login",
		fmt.Sprintf(`{"businessEmail":%q,"password":%q}`, env.agentA.BusinessEmail, ph112AgentAPass))
	env.agentBToken = env.login("/api/v1/agent/login",
		fmt.Sprintf(`{"businessEmail":%q,"password":%q}`, env.agentB.BusinessEmail, ph112AgentBPass))
	env.adminToken = env.login("/api/v1/system/login",
		fmt.Sprintf(`{"email":%q,"password":%q}`, env.admin.Email, ph112AdminPass))
	return env
}

func (e *ph112Env) do(method, path, header, token, body string) *httptest.ResponseRecorder {
	e.t.Helper()
	w := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if header != "" && token != "" {
		req.Header.Set(header, token)
	}
	req.RemoteAddr = "10.60.0.1:45678"
	e.r.ServeHTTP(w, req)
	return w
}

// login drives the real login endpoint and returns the minted token. It never prints the token.
func (e *ph112Env) login(route, body string) string {
	e.t.Helper()
	w := e.do(http.MethodPost, route, "", "", body)
	var envelope struct {
		Code int `json:"code"`
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
		Msg string `json:"msg"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &envelope); err != nil {
		e.t.Fatalf("login %s: decode envelope: %v (status=%d)", route, err, w.Code)
	}
	if w.Code != http.StatusOK || envelope.Code != 0 || envelope.Data.Token == "" {
		e.t.Fatalf("login %s: want HTTP 200 + success + token, got status=%d code=%d tokenEmpty=%v msg=%q",
			route, w.Code, envelope.Code, envelope.Data.Token == "", envelope.Msg)
	}
	return envelope.Data.Token
}

// data decodes the {code,data,msg} envelope and returns data as generic JSON.
func (e *ph112Env) data(w *httptest.ResponseRecorder) any {
	e.t.Helper()
	var envelope struct {
		Code int             `json:"code"`
		Data json.RawMessage `json:"data"`
		Msg  string          `json:"msg"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &envelope); err != nil {
		e.t.Fatalf("decode envelope: %v body=%s", err, w.Body.String())
	}
	var data any
	if len(envelope.Data) > 0 {
		if err := json.Unmarshal(envelope.Data, &data); err != nil {
			e.t.Fatalf("decode data: %v body=%s", err, w.Body.String())
		}
	}
	return data
}

// ph112WalkKeys visits every key/value pair anywhere in a decoded JSON document.
func ph112WalkKeys(v any, visit func(key string, value any)) {
	switch node := v.(type) {
	case map[string]any:
		for k, child := range node {
			visit(k, child)
			ph112WalkKeys(child, visit)
		}
	case []any:
		for _, child := range node {
			ph112WalkKeys(child, visit)
		}
	}
}

// T-01: an agent asking for another agent's booking gets 404 — not 403 (no existence oracle),
// not 200. The owner's own read must still succeed, so the test cannot pass on a missing row.
func Test_T_PH1_12a_CrossTenantAgentBookingIs404(t *testing.T) {
	env := newPH112Env(t)
	cases := []struct {
		name       string
		token      string
		bookingID  uint
		wantStatus int
	}{
		{"agent A reads its own booking", env.agentAToken, env.bookingA.ID, http.StatusOK},
		{"agent A reads agent B's booking", env.agentAToken, env.bookingB.ID, http.StatusNotFound},
		{"agent B reads agent A's booking", env.agentBToken, env.bookingA.ID, http.StatusNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := env.do(http.MethodGet,
				fmt.Sprintf("/api/v1/booking/manage/detail?id=%d", tc.bookingID),
				middleware.ManageTokenHeader, tc.token, "")
			if w.Code != tc.wantStatus {
				t.Fatalf("%s: want %d, got %d body=%s", tc.name, tc.wantStatus, w.Code, w.Body.String())
			}
			t.Logf("%s: %d", tc.name, w.Code)
		})
	}
}

// T-02: a customer asking for another customer's booking gets 404. The two customers are
// distinct on owner id AND their bookings belong to different vendors, so the scoped query —
// not an incidental shared tenant — is what refuses the read.
func Test_T_PH1_12b_CrossTenantCustomerBookingIs404(t *testing.T) {
	env := newPH112Env(t)
	cases := []struct {
		name       string
		token      string
		bookingID  uint
		wantStatus int
	}{
		{"customer A reads its own booking", env.customerAToken, env.bookingA.ID, http.StatusOK},
		{"customer A reads customer B's booking", env.customerAToken, env.bookingB.ID, http.StatusNotFound},
		{"customer B reads customer A's booking", env.customerBToken, env.bookingA.ID, http.StatusNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := env.do(http.MethodGet,
				fmt.Sprintf("/api/v1/booking/detail?id=%d", tc.bookingID),
				middleware.BxTokenHeader, tc.token, "")
			if w.Code != tc.wantStatus {
				t.Fatalf("%s: want %d, got %d body=%s", tc.name, tc.wantStatus, w.Code, w.Body.String())
			}
			t.Logf("%s: %d", tc.name, w.Code)
		})
	}
}

// T-03: a customer token presented to the admin commission-override route is rejected by the
// system guard with 401. An admin token on the same route is not rejected by auth, which is
// what proves the 401 is the domain boundary and not an unmounted route.
func Test_T_PH1_12c_CustomerTokenOnAdminRouteIs401(t *testing.T) {
	env := newPH112Env(t)
	const overridePath = "/api/v1/payment/commission/override"
	body := fmt.Sprintf(`{"bookingId":%d,"commissionPercent":900,"reason":"ph112 conformance"}`, env.bookingA.ID)
	cases := []struct {
		name       string
		header     string
		token      string
		wantStatus int
	}{
		{"customer token on admin route", middleware.BxTokenHeader, env.customerAToken, http.StatusUnauthorized},
		{"agent token on admin route", middleware.ManageTokenHeader, env.agentAToken, http.StatusUnauthorized},
		// The same tokens presented in the admin header must still be rejected: the split is
		// the signing key + audience (PH1-2), not just which header the client happened to use.
		{"customer token in admin header", middleware.SystemTokenHeader, env.customerAToken, http.StatusUnauthorized},
		{"agent token in admin header", middleware.SystemTokenHeader, env.agentAToken, http.StatusUnauthorized},
		{"no token on admin route", "", "", http.StatusUnauthorized},
		{"admin token on admin route", middleware.SystemTokenHeader, env.adminToken, http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := env.do(http.MethodPost, overridePath, tc.header, tc.token, body)
			if w.Code != tc.wantStatus {
				t.Fatalf("%s: want %d, got %d body=%s", tc.name, tc.wantStatus, w.Code, w.Body.String())
			}
			t.Logf("%s: %d", tc.name, w.Code)
		})
	}
}

// T-04: an unauthenticated write on the customer booking route is 401 before the handler.
// A customer token on the same route is not 401, so the route is reachable and the 401 comes
// from the guard rather than from a route that does not exist.
func Test_T_PH1_12d_UnauthenticatedCustomerWriteIs401(t *testing.T) {
	env := newPH112Env(t)
	body := `{"type":"package","packageId":1,"travelerCount":1}`
	cases := []struct {
		name       string
		header     string
		token      string
		wantStatus int
	}{
		{"unauthenticated POST /api/v1/booking", "", "", http.StatusUnauthorized},
		{"customer token POST /api/v1/booking", middleware.BxTokenHeader, env.customerAToken, http.StatusOK},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := env.do(http.MethodPost, "/api/v1/booking", tc.header, tc.token, body)
			if w.Code != tc.wantStatus {
				t.Fatalf("%s: want %d, got %d body=%s", tc.name, tc.wantStatus, w.Code, w.Body.String())
			}
			t.Logf("%s: %d", tc.name, w.Code)
		})
	}
}

// T-05: the vendor surfaces carry no passport in the clear.
//
// Two surfaces are asserted because §8 names the public agent-detail while the Phase 1 exit
// checklist says "passport masking in vendor response": (a) the public agent-detail payload
// must contain no passport/vendor-PII field at all, and (b) the vendor's own booking detail
// must mask the traveler passport before the booking reaches processing. Both are body-level
// checks; the masking format is not asserted beyond "not the stored plaintext", per §8's
// under-specification (recorded in the PH1-12 report, not invented here).
func Test_T_PH1_12e_VendorResponsePassportMasked(t *testing.T) {
	env := newPH112Env(t)
	w := env.do(http.MethodGet,
		fmt.Sprintf("/api/v1/customer/agent/detail?agentId=%d", env.agentA.ID), "", "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("public agent detail: want 200, got %d body=%s", w.Code, w.Body.String())
	}
	payload := env.data(w)
	ph112WalkKeys(payload, func(key string, value any) {
		lower := strings.ToLower(key)
		for _, forbidden := range []string{"passport", "license", "licence", "email", "phone"} {
			if strings.Contains(lower, forbidden) {
				t.Fatalf("public agent detail leaked field %q (=%v)", key, value)
			}
		}
	})
	if strings.Contains(w.Body.String(), ph112AgentLicense) || strings.Contains(w.Body.String(), ph112AgentPassport) {
		t.Fatalf("public agent detail leaked a stored vendor identifier: %s", w.Body.String())
	}
	t.Logf("public agent detail carries no vendor PII field and no stored identifier")

	vendor := env.do(http.MethodGet,
		fmt.Sprintf("/api/v1/booking/manage/detail?id=%d", env.bookingA.ID),
		middleware.ManageTokenHeader, env.agentAToken, "")
	if vendor.Code != http.StatusOK {
		t.Fatalf("vendor booking detail: want 200, got %d body=%s", vendor.Code, vendor.Body.String())
	}
	travelers, _ := env.data(vendor).(map[string]any)["travelers"].([]any)
	if len(travelers) == 0 {
		t.Fatalf("vendor booking detail returned no travelers: %s", vendor.Body.String())
	}
	traveler := travelers[0].(map[string]any)
	masked, _ := traveler["passport_masked"].(string)
	if masked == "" {
		t.Fatalf("vendor booking detail has no passport field: %v", traveler)
	}
	if masked == ph112AgentPassport {
		t.Fatalf("vendor saw the traveler passport in the clear before processing: %q", masked)
	}
	if strings.Contains(vendor.Body.String(), ph112AgentPassport) {
		t.Fatalf("vendor booking detail leaked the raw passport: %s", vendor.Body.String())
	}
	t.Logf("vendor passport at requested status = %q (raw value not present)", masked)
}

// T-06: the public agent-detail payload carries no commission_percent — the field is absent,
// not zero, and no value in the body equals the seeded commercial term.
func Test_T_PH1_12f_PublicAgentDetailHasNoCommission(t *testing.T) {
	env := newPH112Env(t)
	w := env.do(http.MethodGet,
		fmt.Sprintf("/api/v1/customer/agent/detail?agentId=%d", env.agentA.ID), "", "", "")
	if w.Code != http.StatusOK {
		t.Fatalf("public agent detail: want 200, got %d body=%s", w.Code, w.Body.String())
	}
	payload := env.data(w)
	ph112WalkKeys(payload, func(key string, value any) {
		lower := strings.ToLower(key)
		for _, forbidden := range []string{"commission_percent", "commissionpercent", "slahours", "sla_hours", "approvedby", "approved_by", "rejectedreason", "rejected_reason"} {
			if strings.ReplaceAll(lower, "-", "_") == forbidden {
				t.Fatalf("public agent detail leaked %q (=%v)", key, value)
			}
		}
	})
	// The seeded value is 1234 basis points; it must not appear as any value either.
	var leaked bool
	ph112WalkKeys(payload, func(_ string, value any) {
		if num, ok := value.(float64); ok && num == 1234 {
			leaked = true
		}
	})
	if leaked {
		t.Fatalf("public agent detail exposed the vendor commission value: %s", w.Body.String())
	}
	t.Logf("public agent detail carries no commission_percent / sla / reviewer field")
}
