package catalog

import (
	"github.com/gin-gonic/gin"
	"github.com/mo7amed4522/tayara_api/middleware"
)

type CustomTripRouter struct{}

// InitCustomTripRouter registers custom-trip builder endpoints:
//   - public   : the agent's active template + country/document lookups (customer app browsing)
//   - customer : the same template lookup on the app path (no login needed) + request submit (JWT)
//   - manage   : agent template/requirement CRUD (agent JWT required)
func (r CustomTripRouter) InitCustomTripRouter(publicGroup, manageGroup *gin.RouterGroup) {
	public := publicGroup.Group("api/v1/catalog/public/custom-trip")
	// customerPublic and customer share the app-facing prefix; browsing endpoints stay
	// unauthenticated while submitting a request requires the customer JWT.
	customerPublic := publicGroup.Group("api/v1/catalog/custom-trip")
	customer := publicGroup.Group("api/v1/catalog/custom-trip")
	customer.Use(middleware.BxDomainJWTAuth())
	manage := manageGroup.Group("api/v1/catalog")

	{
		public.GET("template", customTripApi.GetPublicTemplate)
		public.GET("countries", customTripApi.ListCountries)
		public.GET("document-types", customTripApi.ListDocumentTypes)
	}
	{
		// Paths the Flutter app calls directly (GET /api/v1/catalog/custom-trip/template?...).
		customerPublic.GET("template", customTripApi.GetPublicTemplate)
		customerPublic.GET("countries", customTripApi.ListCountries)
		customerPublic.GET("document-types", customTripApi.ListDocumentTypes)
	}
	{
		customer.POST("request", customTripApi.SubmitRequest)
	}
	{
		manage.POST("templates", customTripApi.CreateTemplate)
		manage.PUT("templates", customTripApi.UpdateTemplate)
		manage.DELETE("templates", customTripApi.DeleteTemplate)
		manage.GET("templates", customTripApi.ListOwnTemplates)
		manage.GET("templates/detail", customTripApi.GetOwnTemplate)
		manage.POST("templates/requirements", requirementApi.SetProfiles)
		manage.GET("templates/requirements", requirementApi.GetProfiles)
		manage.GET("custom-trip/requests", customTripApi.ListAgentRequests)
		manage.POST("custom-trip/requests/offer", customTripApi.OfferRequest)
	}
}
