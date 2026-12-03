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

	publicGroup.Use(middleware.AuthRateLimit())
	bxPrivate := publicGroup.Group("")
	bxPrivate.Use(middleware.BxDomainJWTAuth())
	managePrivate := publicGroup.Group("")
	managePrivate.Use(middleware.ManageJWTAuth())
	systemPrivate := publicGroup.Group("")
	systemPrivate.Use(middleware.SystemJWTAuth())
	systemPrivate.Use(middleware.CasbinHandler())

	// admin
	router.RouterGroupApp.System.InitSysAdminProfileRouter(publicGroup, systemPrivate)
	router.RouterGroupApp.System.InitCasbinRouter(systemPrivate)
	router.RouterGroupApp.Manage.InitAgentRouter(publicGroup, managePrivate, systemPrivate)
	router.RouterGroupApp.BxApi.InitUserRouter(publicGroup, bxPrivate, systemPrivate)
	router.RouterGroupApp.BxApi.InitHomeRouter(publicGroup, bxPrivate)
	router.RouterGroupApp.BxApi.InitAgentDetailRouter(publicGroup)
	router.RouterGroupApp.Catalog.InitCatalogRouter(publicGroup, managePrivate, systemPrivate)
	router.RouterGroupApp.Catalog.InitCustomTripRouter(publicGroup, managePrivate)
	router.RouterGroupApp.Booking.InitBookingRouter(publicGroup, bxPrivate, managePrivate, systemPrivate)
	router.RouterGroupApp.Payment.InitPaymentRouter(publicGroup, bxPrivate, managePrivate, systemPrivate)
	router.RouterGroupApp.Engage.InitEngageRouter(publicGroup, bxPrivate, systemPrivate)
	router.RouterGroupApp.BxApi.InitExploreRouter(publicGroup, bxPrivate, managePrivate)
	router.RouterGroupApp.Analytics.InitAnalyticsRouter(managePrivate, systemPrivate)
	router.RouterGroupApp.Support.InitSupportRouter(publicGroup, bxPrivate, systemPrivate)
	router.RouterGroupApp.Base.InitLookupRouter(publicGroup, systemPrivate)
	router.RouterGroupApp.Recommendation.InitRecommendationRouter(publicGroup, systemPrivate)
	router.RouterGroupApp.Search.InitSearchRouter(systemPrivate)
	router.RouterGroupApp.Export.InitExportRouter(systemPrivate)
	router.RouterGroupApp.Ticket.InitTicketRouter(systemPrivate)
}
