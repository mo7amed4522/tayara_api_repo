// Package system seeds platform admin accounts, password-reset tokens, and default
// Casbin RBAC policies so a test app has admins to log into the System dashboard
// (SystemJWTAuth) and an authority matrix ready for route-guard enforcement.
package system

import (
	"context"
	"time"

	adapter "github.com/casbin/gorm-adapter/v3"
	basemodel "github.com/mo7amed4522/tayara_api/model/base"
	sysmodel "github.com/mo7amed4522/tayara_api/model/system"
	"github.com/mo7amed4522/tayara_api/service/system"
	"github.com/mo7amed4522/tayara_api/source/rbac"
	"github.com/mo7amed4522/tayara_api/utils"
	"gorm.io/gorm"
)

// initOrderAdmin runs after geography seed (initOrderGeography+1).
const initOrderAdmin = system.InitOrderExternal + 2

// initOrderCasbin runs after admin seed so the authority-id→route matrix is
// populated once the platform is bootstrapped.
const initOrderCasbin = system.InitOrderExternal + 3

type adminInit struct{}

func init() {
	system.RegisterInit(initOrderAdmin, &adminInit{})
	system.RegisterInit(initOrderCasbin, &casbinInit{})
}

func (a *adminInit) InitializerName() string { return "demo_system_admins" }

// MigrateTable/TableCreated are no-ops: tables migrate via gorm_biz AutoMigrate.
func (a *adminInit) MigrateTable(ctx context.Context) (context.Context, error) { return ctx, nil }
func (a *adminInit) TableCreated(ctx context.Context) bool                     { return true }

func (a *adminInit) DataInserted(ctx context.Context) bool {
	db, ok := ctx.Value("db").(*gorm.DB)
	if !ok || db == nil {
		return false
	}
	var c int64
	return db.Model(&sysmodel.SysAdminProfile{}).Count(&c).Error == nil && c > 0
}

func (a *adminInit) InitializeData(ctx context.Context) (context.Context, error) {
	db, ok := ctx.Value("db").(*gorm.DB)
	if !ok || db == nil {
		return ctx, system.ErrMissingDBContext
	}
	password := utils.BcryptHash("123456") // demo password for every seeded admin

	admins := []sysmodel.SysAdminProfile{
		{
			Username: "admin", NickName: "Platform Admin", Password: password,
			PhoneCountryCode: "+971", Phone: "0501111111", Email: "admin@tayara.test",
			Department: "Operations", JobTitle: "Super Admin",
		},
		{
			Username: "moderator", NickName: "Content Moderator", Password: password,
			PhoneCountryCode: "+971", Phone: "0502222222", Email: "moderator@tayara.test",
			Department: "Content", JobTitle: "Package Moderator",
		},
		{
			Username: "finance", NickName: "Finance Officer", Password: password,
			PhoneCountryCode: "+971", Phone: "0503333333", Email: "finance@tayara.test",
			Department: "Finance", JobTitle: "Refunds & Payouts",
		},
		{
			Username: "support", NickName: "Support Lead", Password: password,
			PhoneCountryCode: "+971", Phone: "0504444444", Email: "support@tayara.test",
			Department: "Support", JobTitle: "Customer Support Lead",
		},
		{
			Username: "risk", NickName: "Risk Analyst", Password: password,
			PhoneCountryCode: "+971", Phone: "0505555555", Email: "risk@tayara.test",
			Department: "Risk", JobTitle: "Fraud & Risk Analyst",
		},
		{
			Username: "marketing", NickName: "Marketing Manager", Password: password,
			PhoneCountryCode: "+971", Phone: "0506666666", Email: "marketing@tayara.test",
			Department: "Marketing", JobTitle: "Campaigns & Ads",
		},
		{
			Username: "analyst", NickName: "Business Analyst", Password: password,
			PhoneCountryCode: "+971", Phone: "0507777777", Email: "analyst@tayara.test",
			Department: "Analytics", JobTitle: "Business Intelligence",
		},
		{
			Username: "content", NickName: "Content Lead", Password: password,
			PhoneCountryCode: "+971", Phone: "0508888888", Email: "content@tayara.test",
			Department: "Content", JobTitle: "Explore & Editorial",
		},
	}
	if err := db.Create(&admins).Error; err != nil {
		return ctx, err
	}

	// A single-use password-reset token for the admin (email-recovery flow demo).
	now := time.Now().Add(48 * time.Hour)
	reset := []sysmodel.PasswordReset{
		{
			Email: "admin@tayara.test", Role: "admin",
			TokenHash: utils.BcryptHash("reset-token-demo-0001"), Used: false, ExpiresAt: &now,
		},
		{
			Email: "moderator@tayara.test", Role: "admin",
			TokenHash: utils.BcryptHash("reset-token-demo-0002"), Used: false, ExpiresAt: &now,
		},
		{
			Email: "finance@tayara.test", Role: "admin",
			TokenHash: utils.BcryptHash("reset-token-demo-0003"), Used: true, ExpiresAt: &now,
		},
		{
			Email: "risk@tayara.test", Role: "admin",
			TokenHash: utils.BcryptHash("reset-token-demo-0004"), Used: false, ExpiresAt: &now,
		},
	}
	if err := db.Create(&reset).Error; err != nil {
		return ctx, err
	}

	// One audited settings change (base_setting_change_history) for the admin who ran it.
	adminID := uint(1)
	if err := db.Create(&[]basemodel.SettingChangeHistory{
		{Section: "commission", Key: "basic_plan_percent", OldValue: "500", NewValue: "550", ChangedBy: &adminID},
	}).Error; err != nil {
		return ctx, err
	}
	return ctx, nil
}

// ─── Casbin RBAC seed ────────────────────────────────────────────────────────

type casbinInit struct{}

func (c *casbinInit) InitializerName() string { return "demo_casbin_default_policies" }

func (c *casbinInit) MigrateTable(ctx context.Context) (context.Context, error) { return ctx, nil }
func (c *casbinInit) TableCreated(ctx context.Context) bool                     { return true }

// legacySubjects are the numeric authority ids the previous seed wrote. They are
// removed on seed because CasbinHandler now enforces role names, not ids.
var legacySubjects = []string{"1", "2", "3"}

// DataInserted gates the seed on the four-role matrix being present, so a fresh
// database seeds once and an existing one is not re-inserted on every boot.
func (c *casbinInit) DataInserted(ctx context.Context) bool {
	db, ok := ctx.Value("db").(*gorm.DB)
	if !ok || db == nil {
		return false
	}
	var count int64
	return db.Model(&adapter.CasbinRule{}).
		Where("ptype = ? AND v0 IN ?", "p", rbac.Roles()).
		Count(&count).Error == nil && count > 0
}

// InitializeData seeds the four-role admin route matrix (PH1-4):
//
//	p <role> <path> <method>
//
// where <role> is one of ceo / ops_admin / support / finance and <path> is the
// registered path including the router prefix. The matrix is owned by
// source/rbac so the seeded and tested policies are the same rows.
//
// The seed is idempotent and reconciling: it deletes the legacy numeric-authority
// rows (1/2/3) and any previous four-role rows before inserting, so two runs
// produce the same table. To revert, delete where v0 IN the four role names.
func (c *casbinInit) InitializeData(ctx context.Context) (context.Context, error) {
	db, ok := ctx.Value("db").(*gorm.DB)
	if !ok || db == nil {
		return ctx, system.ErrMissingDBContext
	}

	// Reconcile first: the legacy authority-2/3 rows named agent and customer
	// routes that were never mounted behind Casbin, and authority-1 rows used
	// numeric subjects that this task replaces with role names.
	if err := db.Where("ptype = ? AND (v0 IN ? OR v0 IN ?)", "p", rbac.Roles(), legacySubjects).
		Delete(&adapter.CasbinRule{}).Error; err != nil {
		return ctx, err
	}

	rows := rbac.Rows()
	rules := make([]adapter.CasbinRule, 0, len(rows))
	for _, row := range rows {
		rules = append(rules, adapter.CasbinRule{
			Ptype: "p",
			V0:    row.Role,
			V1:    row.Path,
			V2:    row.Method,
		})
	}
	if len(rules) > 0 {
		if err := db.Create(&rules).Error; err != nil {
			return ctx, err
		}
	}
	return ctx, nil
}
