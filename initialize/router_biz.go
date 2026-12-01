package initialize

import (
	"github.com/gin-gonic/gin"
	"github.com/mo7amed4522/tayara_api/middleware"
	"github.com/mo7amed4522/tayara_api/router"
)

func holder(routers ...*gin.RouterGroup) {
	_ = routers
}
func initBizRouter(routers ...*gin.RouterGroup) {
	privateGroup := routers[0]
	publicGroup := routers[1]
	bxPrivateGroup := routers[2]
	holder(publicGroup, privateGroup, bxPrivateGroup)

	// Guard the unauthenticated credential endpoints (login/register/firebase-login)
	// against brute-force and credential-stuffing before any route group is mounted.
	publicGroup.Use(middleware.AuthRateLimit())

	bxPrivate := publicGroup.Group("")
	bxPrivate.Use(middleware.BxDomainJWTAuth())
	managePrivate := publicGroup.Group("")
	managePrivate.Use(middleware.ManageJWTAuth())
	systemPrivate := publicGroup.Group("")
	systemPrivate.Use(middleware.SystemJWTAuth())
	// PH1-4: route-level RBAC for admins only. Customer and agent groups are
	// deliberately left without Casbin: they are guarded by principal type
	// (PH1-3) and get data-scope enforcement in PH1-6, not route policies.
	systemPrivate.Use(middleware.CasbinHandler())

	// admin
	router.RouterGroupApp.System.InitSysAdminProfileRouter(publicGroup, systemPrivate)
	router.RouterGroupApp.System.InitCasbinRouter(systemPrivate)

	// identity: agent (dx) registration + admin approval; user (bx) registration + block
	router.RouterGroupApp.Manage.InitAgentRouter(publicGroup, managePrivate, systemPrivate)
	router.RouterGroupApp.BxApi.InitUserRouter(publicGroup, bxPrivate, systemPrivate)
	router.RouterGroupApp.BxApi.InitHomeRouter(publicGroup, bxPrivate)
	router.RouterGroupApp.BxApi.InitAgentDetailRouter(publicGroup)

	// catalog (packages by agent, moderation by admin, browsing by public/buyer)
	router.RouterGroupApp.Catalog.InitCatalogRouter(publicGroup, managePrivate, systemPrivate)
	router.RouterGroupApp.Catalog.InitCustomTripRouter(publicGroup, managePrivate)

	// booking lifecycle (user requests, agent reviews/offers, admin monitors/force-cancels)
	// PH1-5: the buyer group is the customer guard (X-token), not publicGroup anymore.
	// PH1-7: publicGroup is passed only so the token-authenticated document fetch route can
	// be mounted outside every auth guard.
	router.RouterGroupApp.Booking.InitBookingRouter(publicGroup, bxPrivate, managePrivate, systemPrivate)

	// payment (user opens payment + Stripe webhook; admin captures/refunds; agent payout views)
	// PH1-5: creating a payment moved behind the customer guard; the provider webhooks
	// stay on publicGroup because Stripe/PayPal call them without a user token.
	router.RouterGroupApp.Payment.InitPaymentRouter(publicGroup, bxPrivate, managePrivate, systemPrivate)

	// engage (reviews, ads, notifications, wishlist/shares/coupons, devices)
	router.RouterGroupApp.Engage.InitEngageRouter(publicGroup, bxPrivate, systemPrivate)

	// explore topics (public topics, agent package-topic mgmt, admin topic CRUD)
	router.RouterGroupApp.BxApi.InitExploreRouter(publicGroup, bxPrivate, managePrivate)

	// analytics (admin aggregate cards + agent dashboard card)
	router.RouterGroupApp.Analytics.InitAnalyticsRouter(managePrivate, systemPrivate)

	// support chat (customer tickets + staff inbox, presence, attachments)
	router.RouterGroupApp.Support.InitSupportRouter(publicGroup, bxPrivate, systemPrivate)

	// base lookups (shared categories + settings change history)
	router.RouterGroupApp.Base.InitLookupRouter(publicGroup, systemPrivate)

	// recommendations (admin review/engine run + public approved list)
	router.RouterGroupApp.Recommendation.InitRecommendationRouter(publicGroup, systemPrivate)

	// nice-to-have / v2: admin global search, CSV export, e-ticket PDF.
	router.RouterGroupApp.Search.InitSearchRouter(systemPrivate)
	router.RouterGroupApp.Export.InitExportRouter(systemPrivate)
	router.RouterGroupApp.Ticket.InitTicketRouter(systemPrivate)
}
