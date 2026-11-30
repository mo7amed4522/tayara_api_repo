package payment

import (
	"time"

	paymodel "github.com/mo7amed4522/tayara_api/model/payment"
	"github.com/mo7amed4522/tayara_api/source/seedkit"
	"gorm.io/gorm"
)

type payableBooking struct {
	ID                uint
	BookingCode       string
	UserID            uint
	AgentID           uint
	BookingStatus     string
	PaymentStatus     string
	AmountGross       int64
	DiscountAmount    int64
	CommissionPercent int64
	PaidAt            *time.Time
	CapturedAt        *time.Time
	CancelledAt       *time.Time
}

// seedGeneratedPayments creates the money trail for every captured/refunded booking that does not
// have a payment transaction yet, then the matching refunds, payouts and commission records. The
// hand-written hero payments (pi_100x) are left untouched, so their ids keep working.
func seedGeneratedPayments(db *gorm.DB, now time.Time) error {
	var bookings []payableBooking
	if err := db.Table("bookings").
		Select("id, booking_code, user_id, agent_id, booking_status, payment_status, amount_gross, discount_amount, commission_percent, paid_at, captured_at, cancelled_at").
		Where("payment_status IN ?", []string{"captured", "refunded", "partially_refunded", "authorized", "pending"}).
		Order("id asc").Scan(&bookings).Error; err != nil {
		return err
	}
	if len(bookings) == 0 {
		return nil
	}

	var existing []uint
	_ = db.Table("payment_transactions").Pluck("booking_id", &existing).Error
	hasTxn := make(map[uint]bool, len(existing))
	for _, id := range existing {
		hasTxn[id] = true
	}

	methods := []string{"card", "apple_pay", "google_pay", "tabby"}
	providers := []string{"stripe", "stripe", "stripe", "tabby"}

	txs := make([]paymodel.PaymentTransaction, 0, len(bookings))
	now2 := now
	for i, b := range bookings {
		if hasTxn[b.ID] {
			continue
		}
		amount := b.AmountGross - b.DiscountAmount
		if amount <= 0 {
			amount = b.AmountGross
		}
		fee := seedkit.MoneyPercentOf(amount, 230)
		commission := seedkit.MoneyPercentOf(amount, b.CommissionPercent)
		agentShare := amount - fee - commission
		status := "captured"
		capturedAt := b.CapturedAt
		if capturedAt == nil {
			capturedAt = b.PaidAt
		}
		if capturedAt == nil {
			capturedAt = seedkit.Days(now2, -(20 - i%15))
		}
		var refundedAt *time.Time
		switch b.PaymentStatus {
		case "refunded":
			status = "refunded"
			refundedAt = b.CancelledAt
			if refundedAt == nil {
				refundedAt = seedkit.Days(now2, -5)
			}
		case "partially_refunded":
			status = "partially_refunded"
		case "authorized":
			// Card authorized but not captured yet: no fee/commission is booked.
			status = "authorized"
			fee, commission, agentShare = 0, 0, 0
			capturedAt = nil
		case "pending":
			// A failed/abandoned checkout attempt, kept for payment-attempt analytics.
			status = "failed"
			fee, commission, agentShare = 0, 0, 0
			capturedAt = nil
		}
		txs = append(txs, paymodel.PaymentTransaction{
			BookingID: b.ID, UserID: b.UserID, AgentID: b.AgentID,
			Provider: providers[i%len(providers)], PaymentMethod: methods[i%len(methods)],
			IntentID:          intentIDFor(b),
			Amount:            amount,
			FeeBPS:            230,
			FeeAmount:         fee,
			CommissionPercent: b.CommissionPercent,
			CommissionAmount:  commission,
			AgentShare:        agentShare,
			Currency:          "AED",
			Status:            status,
			CapturedAt:        capturedAt,
			RefundedAt:        refundedAt,
		})
	}
	if len(txs) == 0 {
		return nil
	}
	if err := db.Create(&txs).Error; err != nil {
		return err
	}

	// ── Refunds for refunded bookings ───────────────────────────────────────
	var txRows []paymodel.PaymentTransaction
	if err := db.Where("status = ?", "refunded").Find(&txRows).Error; err != nil {
		return err
	}
	var refundedBookingIDs []uint
	for _, t := range txRows {
		refundedBookingIDs = append(refundedBookingIDs, t.BookingID)
	}
	var refundedBookings []payableBooking
	if len(refundedBookingIDs) > 0 {
		_ = db.Table("bookings").
			Select("id, booking_code, amount_gross, discount_amount, cancelled_at").
			Where("id IN ?", refundedBookingIDs).Scan(&refundedBookings).Error
	}
	byBooking := make(map[uint]paymodel.PaymentTransaction, len(txRows))
	for _, t := range txRows {
		byBooking[t.BookingID] = t
	}
	existingRefunds := map[uint]bool{}
	var refundBookingIDs []uint
	_ = db.Table("refunds").Pluck("booking_id", &refundBookingIDs).Error
	for _, id := range refundBookingIDs {
		existingRefunds[id] = true
	}

	refunds := make([]paymodel.Refund, 0, len(refundedBookings))
	for i, b := range refundedBookings {
		tx, ok := byBooking[b.ID]
		if !ok || existingRefunds[b.ID] {
			continue
		}
		amount := tx.Amount
		if amount == 0 {
			amount = b.AmountGross - b.DiscountAmount
		}
		refunds = append(refunds, paymodel.Refund{
			PaymentTransactionID: tx.ID, BookingID: b.ID,
			RefundType: "full", Amount: amount,
			Reason: "Booking cancelled by agreement", ProviderRefundID: "re_gen_" + b.BookingCode,
			Status: "succeeded", InitiatedBy: seedkit.UintPtr(1),
			InitiatedAt: b.CancelledAt,
		})
		_ = i
	}
	if len(refunds) > 0 {
		if err := db.Create(&refunds).Error; err != nil {
			return err
		}
	}

	// ── Payouts for completed / issued bookings ─────────────────────────────
	var payable []payableBooking
	if err := db.Table("bookings").
		Select("id, booking_code, agent_id, booking_status, amount_gross, discount_amount, commission_percent, captured_at").
		Where("booking_status IN ?", []string{"completed", "issued_ready", "processing", "docs_submitted", "booking_confirmed"}).
		Where("payment_status = ?", "captured").
		Order("id asc").Scan(&payable).Error; err != nil {
		return err
	}
	paidBookings := map[uint]bool{}
	var payoutBookingIDs []uint
	_ = db.Table("payouts").Pluck("booking_id", &payoutBookingIDs).Error
	for _, id := range payoutBookingIDs {
		paidBookings[id] = true
	}
	payouts := make([]paymodel.Payout, 0, len(payable))
	for i, b := range payable {
		if paidBookings[b.ID] {
			continue
		}
		amount := b.AmountGross - b.DiscountAmount
		fee := seedkit.MoneyPercentOf(amount, 230)
		commission := seedkit.MoneyPercentOf(amount, b.CommissionPercent)
		share := amount - fee - commission
		p := paymodel.Payout{
			BookingID: b.ID, AgentID: b.AgentID, AgentShare: share,
			PayoutStatus: "pending", Method: "manual",
			RequestedAt: seedkit.Days(now, -(10 - i%8)),
		}
		if i%3 == 0 || b.BookingStatus == "completed" {
			p.PayoutStatus = "paid"
			p.ReferenceNumber = "TRX-" + b.BookingCode
			p.PaidAt = seedkit.Days(now, -(4 + i%5))
			p.PaidBy = seedkit.UintPtr(1)
			p.AdminNotes = "Bank transfer verified against agent confirmation file"
		}
		payouts = append(payouts, p)
	}
	if len(payouts) > 0 {
		if err := db.Create(&payouts).Error; err != nil {
			return err
		}
	}

	// ── Commission records for every paid transaction ───────────────────────
	plans := []string{"basic", "premium", "custom", "enterprise", "starter"}
	commissionBooking := map[uint]bool{}
	var commissionBookingIDs []uint
	_ = db.Table("commission_records").Pluck("booking_id", &commissionBookingIDs).Error
	for _, id := range commissionBookingIDs {
		commissionBooking[id] = true
	}
	commissions := make([]paymodel.CommissionRecord, 0, len(txs))
	for i, t := range txs {
		if commissionBooking[t.BookingID] || (t.Status != "captured" && t.Status != "refunded" && t.Status != "partially_refunded") {
			continue
		}
		status := "captured"
		commissions = append(commissions, paymodel.CommissionRecord{
			BookingID: t.BookingID, AgentID: t.AgentID, PlanType: plans[i%len(plans)],
			GrossAmount: t.Amount, StripeFee: t.FeeAmount,
			CommissionPercent: t.CommissionPercent, CommissionAmount: t.CommissionAmount,
			AgentShare: t.AgentShare, Status: status,
		})
	}
	if len(commissions) == 0 {
		return nil
	}
	return db.Create(&commissions).Error
}

func intentIDFor(b payableBooking) string {
	return "pi_gen_" + b.BookingCode
}
