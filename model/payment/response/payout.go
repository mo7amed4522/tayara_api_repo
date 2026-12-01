package response

import (
	"time"

	paymentModel "github.com/mo7amed4522/tayara_api/model/payment"
)

// PayoutView is the explicit response projection of payment.Payout.
type PayoutView struct {
	ID              uint       `json:"id"`
	BookingID       uint       `json:"bookingId"`
	AgentID         uint       `json:"agentId"`
	AgentShare      int64      `json:"agentShare"`
	PayoutStatus    string     `json:"payoutStatus"`
	Method          string     `json:"method"`
	ReferenceNumber string     `json:"referenceNumber"`
	AdminNotes      string     `json:"adminNotes"`
	RequestedAt     *time.Time `json:"requestedAt"`
	PaidAt          *time.Time `json:"paidAt"`
	PaidBy          *uint      `json:"paidBy"`
	CreatedAt       time.Time  `json:"CreatedAt"`
	UpdatedAt       time.Time  `json:"UpdatedAt"`
}

// PayoutViewFrom projects a payout row into the response contract.
func PayoutViewFrom(p paymentModel.Payout) PayoutView {
	return PayoutView{
		ID: p.ID, BookingID: p.BookingID, AgentID: p.AgentID, AgentShare: p.AgentShare,
		PayoutStatus: p.PayoutStatus, Method: p.Method, ReferenceNumber: p.ReferenceNumber,
		AdminNotes: p.AdminNotes, RequestedAt: p.RequestedAt, PaidAt: p.PaidAt, PaidBy: p.PaidBy,
		CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
	}
}

// PayoutDetail a payout plus its funding transaction summary.
type PayoutDetail struct {
	PayoutView
	TransactionAmount int64      `json:"transactionAmount"`
	FeeAmount         int64      `json:"feeAmount"`
	CommissionAmount  int64      `json:"commissionAmount"`
	Currency          string     `json:"currency"`
	PaidAt            *time.Time `json:"paidAt"`
}

// AgentEarnings aggregates the agent's payout/earnings views (Agent Dashboard).
type AgentEarnings struct {
	AgentID             uint           `json:"agentId"`
	TotalEarned         int64          `json:"totalEarned"`         // sum of captured agent shares
	TotalPendingPayouts int64          `json:"totalPendingPayouts"` // sum of pending payouts
	TotalPaidOut        int64          `json:"totalPaidOut"`        // sum of paid payouts
	PendingPayouts      []PayoutDetail `json:"pendingPayouts"`
	RecentPayouts       []PayoutDetail `json:"recentPayouts"`
}
