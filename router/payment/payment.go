package payment

import "github.com/gin-gonic/gin"

type PaymentRouter struct{}

// InitPaymentRouter registers payment endpoints:
//   - public   : Stripe/PayPal webhooks (provider callbacks, no user auth)
//   - customer : create payment (buyer, X-token — PH1-5)
//   - manage   : agent payout + earnings views
//   - system   : capture, refund, payout prepare/pay + admin payout list (admin)
func (r PaymentRouter) InitPaymentRouter(publicGroup, customerGroup, manageGroup, systemGroup *gin.RouterGroup) {
	public := publicGroup.Group("api/v1/payment")
	customer := customerGroup.Group("api/v1/payment")
	manage := manageGroup.Group("api/v1/payment/payouts")
	manageCommission := manageGroup.Group("api/v1/payment/commission")
	system := systemGroup.Group("api/v1/payment")

	{
		// Buyer-initiated payment creation requires an authenticated customer.
		customer.POST("", paymentApi.CreatePayment)
		// Provider callbacks are unauthenticated by design (verified by signature).
		public.POST("webhook/stripe", paymentApi.StripeWebhook)
		public.POST("webhook/paypal", paymentApi.PayPalWebhook)
	}
	{
		manage.GET("manage", payoutApi.ListAgentPayouts)
		manage.GET("earnings", payoutApi.AgentEarnings)
		manageCommission.GET("manage", commissionApi.AgentList)
	}
	{
		system.POST("capture", paymentApi.Capture)
		system.POST("refund", paymentApi.Refund)
		system.POST("payouts/prepare", payoutApi.PreparePayouts)
		system.POST("payouts/pay", payoutApi.PayAgent)
		system.GET("payouts", payoutApi.ListAdminPayouts)
		system.POST("commission/override", commissionApi.Override)
		system.GET("commission", commissionApi.List)
	}
}
