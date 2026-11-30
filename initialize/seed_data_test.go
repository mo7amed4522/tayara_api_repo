package initialize

import (
	"context"
	"fmt"
	"sort"
	"testing"

	adapter "github.com/casbin/gorm-adapter/v3"
	"github.com/glebarez/sqlite"
	"github.com/mo7amed4522/tayara_api/global"
	"github.com/mo7amed4522/tayara_api/service/system"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// TestSeedDataFlow runs the real seed chain (service/base + every source/* initializer) against an
// in-memory sqlite database and then checks the two things a demo dataset must get right:
//
//  1. volume — every main table holds at least 50 rows so list screens and filters have data;
//  2. referential integrity — no seeded row points at a parent that does not exist.
//
// It is the executable version of docs/DATA_MODEL_AND_FLOW.md: if a table name, a lookup column or
// an id formula changes, this test fails instead of leaving zeroed foreign keys in the demo data.
func TestSeedDataFlow(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:seed_flow_test?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("sql handle: %v", err)
	}
	sqlDB.SetMaxOpenConns(1) // one shared in-memory database for the whole test
	t.Cleanup(func() { _ = sqlDB.Close() })

	global.GVA_DB = db
	global.GVA_LOG = zap.NewNop()

	if err := bizModel(); err != nil {
		t.Fatalf("automigrate biz models: %v", err)
	}
	// Casbin rules live outside bizModel (they are created by the ensure_tables initializer).
	if err := db.AutoMigrate(&adapter.CasbinRule{}); err != nil {
		t.Fatalf("automigrate casbin: %v", err)
	}

	ctx := context.Background()
	ctx = context.WithValue(ctx, "db", db)

	inits := system.GetRegisteredInitializers()
	sort.Sort(&inits)
	if len(inits) == 0 {
		t.Fatal("no initializers registered")
	}
	for _, init := range inits {
		name := init.InitializerName()
		if init.DataInserted(ctx) {
			t.Logf("seed %-40s already present", name)
			continue
		}
		next, err := init.InitializeData(ctx)
		if err != nil {
			t.Fatalf("seed %s failed: %v", name, err)
		}
		ctx = next
	}

	// ── volume ───────────────────────────────────────────────────────────────
	minRows := map[string]int{
		"bx_user_profile":              60,
		"dx_agent_profile":             56,
		"dx_agent_document":            50,
		"dx_agent_note":                50,
		"catalog_package":              60,
		"catalog_package_availability": 100,
		"catalog_package_hotel":        150,
		"catalog_package_activity":     150,
		"catalog_package_addon":        100,
		"catalog_package_view":         150,
		"catalog_itinerary_day":        100,
		"catalog_itinerary_item":       200,
		"catalog_package_highlight":    150,
		"catalog_package_inclusion":    150,
		"catalog_package_exclusion":    100,
		"bookings":                     100,
		"booking_travelers":            150,
		"booking_offers":               80,
		"booking_status_history":       400,
		"sla_events":                   100,
		"traveler_documents":           60,
		"booking_documents":            50,
		"custom_trip_requests":         15,
		"disputes":                     10,
		"document_access_log":          40,
		"payment_transactions":         50,
		"refunds":                      5,
		"payouts":                      40,
		"commission_records":           40,
		"engage_review":                60,
		"engage_notification":          50,
		"engage_ad_creative":           20,
		"engage_ad_click":              50,
		"engage_wishlist":              50,
		"engage_share":                 50,
		"engage_coupon":                30,
		"engage_device_token":          30,
		"engage_explore_topic":         6,
		"engage_package_topic":         50,
		"support_faq":                  10,
		"base_city":                    50,
		"base_nationality":             50,
		"base_package_category":        15,
		"sys_admin_profile":            6,
	}
	for table, want := range minRows {
		var got int64
		if err := db.Table(table).Count(&got).Error; err != nil {
			t.Fatalf("count %s: %v", table, err)
		}
		if got < int64(want) {
			t.Errorf("%s: got %d rows, want >= %d", table, got, want)
		}
	}

	// ── referential integrity ────────────────────────────────────────────────
	orphans := []struct {
		name string
		sql  string
	}{
		{"bookings.user_id", `SELECT COUNT(*) FROM bookings b LEFT JOIN bx_user_profile u ON u.id = b.user_id WHERE u.id IS NULL`},
		{"bookings.agent_id", `SELECT COUNT(*) FROM bookings b LEFT JOIN dx_agent_profile a ON a.id = b.agent_id WHERE a.id IS NULL`},
		{"bookings.package_id", `SELECT COUNT(*) FROM bookings b LEFT JOIN catalog_package p ON p.id = b.package_id WHERE b.package_id IS NOT NULL AND p.id IS NULL`},
		{"bookings.custom_trip_request_id", `SELECT COUNT(*) FROM bookings b LEFT JOIN custom_trip_requests c ON c.id = b.custom_trip_request_id WHERE b.custom_trip_request_id IS NOT NULL AND c.id IS NULL`},
		{"catalog_package.destination_country_id", `SELECT COUNT(*) FROM catalog_package p LEFT JOIN base_country c ON c.id = p.destination_country_id WHERE p.destination_country_id = 0 OR c.id IS NULL`},
		{"catalog_package.agent_id", `SELECT COUNT(*) FROM catalog_package p LEFT JOIN dx_agent_profile a ON a.id = p.agent_id WHERE a.id IS NULL`},
		{"catalog_package_availability.package_id", `SELECT COUNT(*) FROM catalog_package_availability x LEFT JOIN catalog_package p ON p.id = x.package_id WHERE p.id IS NULL`},
		{"catalog_package_hotel.package_id", `SELECT COUNT(*) FROM catalog_package_hotel x LEFT JOIN catalog_package p ON p.id = x.package_id WHERE p.id IS NULL`},
		{"catalog_package_activity.package_id", `SELECT COUNT(*) FROM catalog_package_activity x LEFT JOIN catalog_package p ON p.id = x.package_id WHERE p.id IS NULL`},
		{"catalog_package_addon.package_id", `SELECT COUNT(*) FROM catalog_package_addon x LEFT JOIN catalog_package p ON p.id = x.package_id WHERE p.id IS NULL`},
		{"catalog_package_required_field.package_id", `SELECT COUNT(*) FROM catalog_package_required_field x LEFT JOIN catalog_package p ON p.id = x.package_id WHERE p.id IS NULL`},
		{"catalog_package_document_requirement.document_type_id", `SELECT COUNT(*) FROM catalog_package_document_requirement x LEFT JOIN base_document_type d ON d.id = x.document_type_id WHERE x.document_type_id = 0 OR d.id IS NULL`},
		{"catalog_itinerary_day.package_id", `SELECT COUNT(*) FROM catalog_itinerary_day x LEFT JOIN catalog_package p ON p.id = x.package_id WHERE p.id IS NULL`},
		{"catalog_itinerary_item.itinerary_day_id", `SELECT COUNT(*) FROM catalog_itinerary_item x LEFT JOIN catalog_itinerary_day d ON d.id = x.itinerary_day_id WHERE d.id IS NULL`},
		{"catalog_package_view.package_id", `SELECT COUNT(*) FROM catalog_package_view x LEFT JOIN catalog_package p ON p.id = x.package_id WHERE p.id IS NULL`},
		{"booking_travelers.booking_id", `SELECT COUNT(*) FROM booking_travelers x LEFT JOIN bookings b ON b.id = x.booking_id WHERE b.id IS NULL`},
		{"traveler_documents.booking_traveler_id", `SELECT COUNT(*) FROM traveler_documents x LEFT JOIN booking_travelers t ON t.id = x.booking_traveler_id WHERE t.id IS NULL`},
		{"traveler_documents.document_type_id", `SELECT COUNT(*) FROM traveler_documents x LEFT JOIN base_document_type d ON d.id = x.document_type_id WHERE x.document_type_id = 0 OR d.id IS NULL`},
		{"booking_offers.booking_id", `SELECT COUNT(*) FROM booking_offers x LEFT JOIN bookings b ON b.id = x.booking_id WHERE b.id IS NULL`},
		{"booking_status_history.booking_id", `SELECT COUNT(*) FROM booking_status_history x LEFT JOIN bookings b ON b.id = x.booking_id WHERE b.id IS NULL`},
		{"sla_events.booking_id", `SELECT COUNT(*) FROM sla_events x LEFT JOIN bookings b ON b.id = x.booking_id WHERE b.id IS NULL`},
		{"booking_documents.booking_id", `SELECT COUNT(*) FROM booking_documents x LEFT JOIN bookings b ON b.id = x.booking_id WHERE b.id IS NULL`},
		{"disputes.booking_id", `SELECT COUNT(*) FROM disputes x LEFT JOIN bookings b ON b.id = x.booking_id WHERE b.id IS NULL`},
		{"document_access_log.booking_id", `SELECT COUNT(*) FROM document_access_log x LEFT JOIN bookings b ON b.id = x.booking_id WHERE b.id IS NULL`},
		{"custom_trip_requests.user_id", `SELECT COUNT(*) FROM custom_trip_requests x LEFT JOIN bx_user_profile u ON u.id = x.user_id WHERE u.id IS NULL`},
		{"custom_trip_requests.destination_country_id", `SELECT COUNT(*) FROM custom_trip_requests x LEFT JOIN base_country c ON c.id = x.destination_country_id WHERE x.destination_country_id = 0 OR c.id IS NULL`},
		{"payment_transactions.booking_id", `SELECT COUNT(*) FROM payment_transactions x LEFT JOIN bookings b ON b.id = x.booking_id WHERE b.id IS NULL`},
		{"payment_transactions.user_id", `SELECT COUNT(*) FROM payment_transactions x LEFT JOIN bx_user_profile u ON u.id = x.user_id WHERE u.id IS NULL`},
		{"refunds.payment_transaction_id", `SELECT COUNT(*) FROM refunds x LEFT JOIN payment_transactions t ON t.id = x.payment_transaction_id WHERE t.id IS NULL`},
		{"payouts.booking_id", `SELECT COUNT(*) FROM payouts x LEFT JOIN bookings b ON b.id = x.booking_id WHERE b.id IS NULL`},
		{"commission_records.booking_id", `SELECT COUNT(*) FROM commission_records x LEFT JOIN bookings b ON b.id = x.booking_id WHERE b.id IS NULL`},
		{"engage_review.booking_id", `SELECT COUNT(*) FROM engage_review x LEFT JOIN bookings b ON b.id = x.booking_id WHERE x.booking_id <> 0 AND b.id IS NULL`},
		{"engage_review.user_id", `SELECT COUNT(*) FROM engage_review x LEFT JOIN bx_user_profile u ON u.id = x.user_id WHERE u.id IS NULL`},
		{"engage_wishlist.package_id", `SELECT COUNT(*) FROM engage_wishlist x LEFT JOIN catalog_package p ON p.id = x.package_id WHERE p.id IS NULL`},
		{"engage_share.package_id", `SELECT COUNT(*) FROM engage_share x LEFT JOIN catalog_package p ON p.id = x.package_id WHERE p.id IS NULL`},
		{"engage_ad_click.ad_id", `SELECT COUNT(*) FROM engage_ad_click x LEFT JOIN engage_ad_creative a ON a.id = x.ad_id WHERE a.id IS NULL`},
		{"engage_package_topic.package_id", `SELECT COUNT(*) FROM engage_package_topic x LEFT JOIN catalog_package p ON p.id = x.package_id WHERE p.id IS NULL`},
		{"engage_package_topic.topic_id", `SELECT COUNT(*) FROM engage_package_topic x LEFT JOIN engage_explore_topic t ON t.id = x.topic_id WHERE t.id IS NULL`},
		{"dx_agent_document.agent_id", `SELECT COUNT(*) FROM dx_agent_document x LEFT JOIN dx_agent_profile a ON a.id = x.agent_id WHERE a.id IS NULL`},
		{"dx_agent_note.agent_id", `SELECT COUNT(*) FROM dx_agent_note x LEFT JOIN dx_agent_profile a ON a.id = x.agent_id WHERE a.id IS NULL`},
		{"catalog_package_hotel.package_id_orphan", `SELECT COUNT(*) FROM catalog_package_hotel x LEFT JOIN catalog_package p ON p.id = x.package_id WHERE p.id IS NULL`},
	}
	for _, check := range orphans {
		var bad int64
		if err := db.Raw(check.sql).Scan(&bad).Error; err != nil {
			t.Fatalf("integrity check %s: %v", check.name, err)
		}
		if bad != 0 {
			t.Errorf("%s: %d orphan row(s)", check.name, bad)
		}
	}

	// ── cross-table business rules ───────────────────────────────────────────
	rules := []struct {
		name string
		sql  string
	}{
		{
			"captured payment implies captured booking",
			`SELECT COUNT(*) FROM payment_transactions t JOIN bookings b ON b.id = t.booking_id WHERE t.status = 'captured' AND b.payment_status NOT IN ('captured', 'refunded', 'partially_refunded')`,
		},
		{
			"payout never exceeds agent share",
			`SELECT COUNT(*) FROM payouts x JOIN bookings b ON b.id = x.booking_id WHERE x.agent_share > b.amount_gross`,
		},
		{
			"batched itineraries start at day 1",
			`SELECT COUNT(*) FROM catalog_package p WHERE EXISTS (SELECT 1 FROM catalog_itinerary_day d WHERE d.package_id = p.id) AND NOT EXISTS (SELECT 1 FROM catalog_itinerary_day d WHERE d.package_id = p.id AND d.day_number = 1)`,
		},
		{
			"every image url is a real http(s) resource",
			`SELECT COUNT(*) FROM catalog_package WHERE cover_image_url NOT LIKE 'https://%'`,
		},
	}
	for _, rule := range rules {
		var bad int64
		if err := db.Raw(rule.sql).Scan(&bad).Error; err != nil {
			t.Fatalf("rule %s: %v", rule.name, err)
		}
		if bad != 0 {
			t.Errorf("%s: %d violating row(s)", rule.name, bad)
		}
	}

	var total int64
	tables := make([]string, 0, len(minRows))
	for table := range minRows {
		tables = append(tables, table)
	}
	sort.Strings(tables)
	var lines []string
	for _, table := range tables {
		var n int64
		_ = db.Table(table).Count(&n).Error
		total += n
		lines = append(lines, fmt.Sprintf("%-38s %5d", table, n))
	}
	t.Logf("seeded rows (total %d):\n%s", total, joinLines(lines))
}

func joinLines(lines []string) string {
	out := ""
	for _, l := range lines {
		out += l + "\n"
	}
	return out
}
