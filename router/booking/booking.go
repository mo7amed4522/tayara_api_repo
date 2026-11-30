package booking

import "github.com/gin-gonic/gin"

type BookingRouter struct{}

// InitBookingRouter registers booking endpoints across the three guard groups:
// customer (buyer, X-token — PH1-5), manage (agent), system (admin).
func (r BookingRouter) InitBookingRouter(customerGroup, manageGroup, systemGroup *gin.RouterGroup) {
	user := customerGroup.Group("api/v1/booking")
	manage := manageGroup.Group("api/v1/booking/manage")
	system := systemGroup.Group("api/v1/booking/admin")

	{
		user.POST("", bookingApi.CreateBooking)
		user.GET("", bookingApi.ListOwnBookings)
		user.GET("detail", bookingApi.GetOwnBooking)
		user.POST("cancel", bookingApi.CancelBooking)
		user.POST("documents", docApi.SubmitDocuments)
		user.GET("documents", docApi.GetUserDocuments)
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
		system.POST("force-cancel", bookingApi.ForceCancel)
		system.POST("kyc", docApi.AdminReviewKYC)
		system.GET("disputes", disputeApi.List)
		system.POST("disputes/resolve", disputeApi.Resolve)
		system.GET("documents/audit", docApi.DocumentAudit)
	}
}
