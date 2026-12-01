package booking

import "github.com/gin-gonic/gin"

type BookingRouter struct{}

// InitBookingRouter registers booking endpoints across the guard groups:
// customer (buyer, X-token — PH1-5), manage (agent), system (admin), plus the one
// unauthenticated document fetch route whose signed token is the credential (PH1-7).
func (r BookingRouter) InitBookingRouter(publicGroup, customerGroup, manageGroup, systemGroup *gin.RouterGroup) {
	user := customerGroup.Group("api/v1/booking")
	manage := manageGroup.Group("api/v1/booking/manage")
	system := systemGroup.Group("api/v1/booking/admin")
	// PH1-7: gated download. No auth middleware by design — the HMAC-signed, expiring token
	// minted by the /documents/url handlers is the only credential this route accepts.
	fetch := publicGroup.Group("api/v1/booking")

	{
		user.POST("", bookingApi.CreateBooking)
		user.GET("", bookingApi.ListOwnBookings)
		user.GET("detail", bookingApi.GetOwnBooking)
		user.POST("cancel", bookingApi.CancelBooking)
		user.POST("documents", docApi.SubmitDocuments)
		user.GET("documents", docApi.GetUserDocuments)
		user.GET("documents/url", docApi.GetDocumentURL)
		user.POST("disputes", disputeApi.Create)
		user.GET("disputes", disputeApi.ListForBooking)
	}
	{
		manage.GET("", bookingApi.ListAgentBookings)
		manage.GET("detail", bookingApi.GetAgentBooking)
		manage.POST("review", bookingApi.ReviewBooking)
		manage.POST("offer", bookingApi.SubmitOffer)
		manage.POST("reject", bookingApi.RejectBooking)
		manage.GET("documents", docApi.AgentDocuments)
		manage.GET("documents/url", docApi.GetAgentDocumentURL)
		manage.POST("documents/upload", docApi.UploadBookingDocument)
		manage.POST("documents/review", docApi.ApproveDocument)
		manage.POST("process", docApi.MarkProcessing)
		manage.POST("issue", docApi.IssueBooking)
		manage.POST("complete", docApi.CompleteBooking)
		manage.POST("hold", bookingApi.SetHold)
		manage.GET("hold/status", bookingApi.HoldStatus)
	}
	{
		system.GET("", bookingApi.ListAllBookings)
		system.GET("detail", bookingApi.GetAdminBooking)
		system.POST("force-cancel", bookingApi.ForceCancel)
		system.POST("kyc", docApi.AdminReviewKYC)
		system.GET("disputes", disputeApi.List)
		system.POST("disputes/resolve", disputeApi.Resolve)
		system.GET("documents/audit", docApi.DocumentAudit)
		system.GET("documents/url", docApi.GetAdminDocumentURL)
	}
	{
		// PH1-7: token-only fetch route (no auth middleware).
		fetch.GET("documents/fetch", docApi.FetchDocument)
	}
}
