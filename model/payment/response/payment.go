package response

import (
	"time"

	"github.com/mo7amed4522/tayara_api/model/payment"
)

// CreatePaymentResp returned to the client so it can complete checkout with the provider
// (Stripe client secret, or a BNPL session id). Never contains card data.
type CreatePaymentResp struct {
	PaymentID    string `json:"paymentId"`
	Provider     string `json:"provider"`
	Method       string `json:"method"`
	IntentID     string `json:"intentId"`
	ClientSecret string `json:"clientSecret"`
	// RedirectURL is the provider-hosted approval page (PayPal). Open it to let the buyer approve.
	RedirectURL string `json:"redirectUrl,omitempty"`
	Amount      int64  `json:"amount"`
	Currency    string `json:"currency"`
	// ChargeAmount/ChargeCurrency are what the provider actually charges (may differ from
	// Amount/Currency when a settlement currency is used, e.g. AED -> USD for PayPal).
	ChargeAmount   int64  `json:"chargeAmount"`
	ChargeCurrency string `json:"chargeCurrency"`
	FXRatePPM      int64  `json:"fxRatePpm,omitempty"`
}

// PaymentTransactionView is the explicit response projection of payment.PaymentTransaction.
// It is a response contract, not the ledger row: a column added to the table stays private
// until it is declared here.
type PaymentTransactionView struct {
	ID                uint       `json:"id"`
	BookingID         uint       `json:"bookingId"`
	UserID            uint       `json:"userId"`
	AgentID           uint       `json:"agentId"`
	Provider          string     `json:"provider"`
	PaymentMethod     string     `json:"paymentMethod"`
	IntentID          string     `json:"intentId"`
	ClientSecret      string     `json:"clientSecret"`
	RedirectURL       string     `json:"redirectUrl"`
	Amount            int64      `json:"amount"`
	FeeBPS            int64      `json:"feeBPS"`
	FeeAmount         int64      `json:"feeAmount"`
	CommissionPercent int64      `json:"commissionPercent"`
	CommissionAmount  int64      `json:"commissionAmount"`
	AgentShare        int64      `json:"agentShare"`
	Currency          string     `json:"currency"`
	ChargeAmount      int64      `json:"chargeAmount"`
	ChargeCurrency    string     `json:"chargeCurrency"`
	FXRatePPM         int64      `json:"fxRatePpm"`
	Status            string     `json:"status"`
	CapturedAt        *time.Time `json:"capturedAt"`
	RefundedAt        *time.Time `json:"refundedAt"`
	CreatedAt         time.Time  `json:"CreatedAt"`
	UpdatedAt         time.Time  `json:"UpdatedAt"`
}

// PaymentTransactionViewFrom projects a payment row into the response contract.
func PaymentTransactionViewFrom(t payment.PaymentTransaction) PaymentTransactionView {
	return PaymentTransactionView{
		ID: t.ID, BookingID: t.BookingID, UserID: t.UserID, AgentID: t.AgentID,
		Provider: t.Provider, PaymentMethod: t.PaymentMethod, IntentID: t.IntentID,
		ClientSecret: t.ClientSecret, RedirectURL: t.RedirectURL, Amount: t.Amount,
		FeeBPS: t.FeeBPS, FeeAmount: t.FeeAmount, CommissionPercent: t.CommissionPercent,
		CommissionAmount: t.CommissionAmount, AgentShare: t.AgentShare, Currency: t.Currency,
		ChargeAmount: t.ChargeAmount, ChargeCurrency: t.ChargeCurrency, FXRatePPM: t.FXRatePPM,
		Status: t.Status, CapturedAt: t.CapturedAt, RefundedAt: t.RefundedAt,
		CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt,
	}
}

// PaymentDetail a payment transaction + its refunds.
type PaymentDetail struct {
	PaymentTransactionView
	Refunds []payment.Refund `json:"refunds"`
}
