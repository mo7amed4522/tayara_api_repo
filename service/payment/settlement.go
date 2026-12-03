package payment

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/mo7amed4522/tayara_api/constants"
	"github.com/mo7amed4522/tayara_api/global"
	bookingModel "github.com/mo7amed4522/tayara_api/model/booking"
	paymentModel "github.com/mo7amed4522/tayara_api/model/payment"
	"github.com/mo7amed4522/tayara_api/service/payment/providers"
	"go.uber.org/zap"
)

// paymentSettingBool reads a runtime System Setting (base_system_setting) with a deploy-time
// fallback, so an admin can flip payment behaviour without a restart.
func paymentSettingBool(key string, fallback bool) bool {
	if global.GVA_DB == nil {
		return fallback
	}
	var value string
	row := struct {
		Value string
	}{}
	if err := global.GVA_DB.Table("base_system_setting").Select("value").
		Where("`key` = ? AND is_active = ?", key, true).Scan(&row).Error; err != nil {
		return fallback
	}
	value = row.Value
	if value == "" {
		return fallback
	}
	v, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return v
}

// SettleExpiredAuthorizations voids (cancels) provider authorizations that were never captured and
// whose reservation hold has expired, when payment.auto_refund_before_capture is on. Before this
// job ReleaseExpiredHolds only moved the booking status; the money side was left dangling.
//
// Stripe/PayPal expose a cancel; providers without one auto-release unused authorizations, so the
// local lifecycle is still moved to `cancelled` (the ledger records the void).
func (p *PaymentServices) SettleExpiredAuthorizations() (voided int, err error) {
	if global.GVA_DB == nil {
		return 0, errors.New("db not init")
	}
	if !paymentSettingBool("auto_refund_before_capture", global.GVA_CONFIG.Travel.Payment.AutoRefundBeforeCapture) {
		return 0, nil
	}
	now := time.Now()
	var bookings []bookingModel.Booking
	if err := global.GVA_DB.Where("booking_status IN ? AND hold_expires_at IS NOT NULL AND hold_expires_at <= ?",
		[]string{constants.BookingStatusAwaitingPayment, constants.BookingStatusPriceExpired}, now).
		Limit(200).Find(&bookings).Error; err != nil {
		return 0, err
	}
	for i := range bookings {
		bk := &bookings[i]
		tx, terr := p.paymentByBooking(bk.ID)
		if terr != nil || tx.Status != constants.PaymentLifecycleAuthorized {
			continue
		}
		ctx := context.Background()
		release, lerr := lockPayment(ctx, bk.ID)
		if lerr != nil {
			continue // another operation owns this payment lifecycle
		}
		// re-read under the lock: capture/refund may have won the race
		tx, terr = p.paymentByBooking(bk.ID)
		if terr != nil || tx.Status != constants.PaymentLifecycleAuthorized {
			release()
			continue
		}
		if prov := providers.Get(tx.PaymentMethod); prov != nil {
			if voider, ok := prov.(providers.Voider); ok {
				if verr := voider.Void(ctx, tx.IntentID, "reservation hold expired"); verr != nil {
					global.GVA_LOG.Warn("failed to void expired authorization",
						zap.Uint("booking_id", bk.ID), zap.Error(verr))
					release()
					continue
				}
			}
		}
		_ = global.GVA_DB.Model(&paymentModel.PaymentTransaction{}).Where("id = ?", tx.ID).
			Update("status", constants.PaymentLifecycleCancelled).Error
		_ = global.GVA_DB.Model(&bookingModel.Booking{}).Where("id = ?", bk.ID).
			Update("payment_status", constants.PaymentStatusCancelled).Error
		_ = p.ledger(ctx, tx.IntentID, constants.PaymentEventCancelled, tx.Provider, tx.PaymentMethod,
			tx.Amount, 0, tx.Currency, constants.TimelineActorSystem, "authorization voided after hold expiry")
		release()
		voided++
	}
	return voided, nil
}

// CaptureCompletedBookings auto-captures authorized payments when payment.auto_capture is on.
//
// Intentional scope note: Capture() moves the booking to paid_confirmed, and a `completed`
// booking is terminal (no backward transition), so the job captures at the first valid capture
// point of the completed path — a booking whose status is `payment_authorized` with an authorized
// transaction. Capturing a `completed` row would capture money and then fail the transition.
func (p *PaymentServices) CaptureCompletedBookings() (captured int, err error) {
	if global.GVA_DB == nil {
		return 0, errors.New("db not init")
	}
	if !paymentSettingBool("auto_capture", global.GVA_CONFIG.Travel.Payment.AutoCapture) {
		return 0, nil
	}
	var bookings []bookingModel.Booking
	if err := global.GVA_DB.Where("booking_status = ? AND payment_status = ?",
		constants.BookingStatusPaymentAuthorized, constants.PaymentStatusAuthorized).
		Limit(200).Find(&bookings).Error; err != nil {
		return 0, err
	}
	for i := range bookings {
		if _, cerr := p.Capture(context.Background(), 0, bookings[i].ID); cerr != nil {
			global.GVA_LOG.Warn("auto-capture failed",
				zap.Uint("booking_id", bookings[i].ID), zap.Error(cerr))
			continue
		}
		captured++
	}
	return captured, nil
}
