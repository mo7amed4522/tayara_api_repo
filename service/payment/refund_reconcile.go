package payment

import (
	"context"
	"errors"
	"time"

	"github.com/mo7amed4522/tayara_api/constants"
	"github.com/mo7amed4522/tayara_api/global"
	paymentModel "github.com/mo7amed4522/tayara_api/model/payment"
	"github.com/mo7amed4522/tayara_api/service/payment/providers"
	"go.uber.org/zap"
)

// maxRefundAttempts is the retry cap before a pending refund is marked failed for manual review.
const maxRefundAttempts = 3

// ReconcileRefunds retries pending provider refunds. A refund row is written pending and only
// flipped to refunded once the provider confirms, so a crash between the provider call and the
// row write leaves work here. Failed rows are retried until the attempt cap, then parked as failed
// for an admin. The ledger event is NOT re-appended on success (the refund event belongs to the
// original Refund call); only the refund row is reconciled.
func (p *PaymentServices) ReconcileRefunds() (reconciled int, err error) {
	if global.GVA_DB == nil {
		return 0, errors.New("db not init")
	}
	cutoff := time.Now().Add(-2 * time.Minute) // leave fresh rows to the request that created them
	var rows []paymentModel.Refund
	if err := global.GVA_DB.Where("status = ? AND attempts < ? AND created_at <= ?",
		constants.RefundStatusPending, maxRefundAttempts, cutoff).
		Order("id asc").Limit(100).Find(&rows).Error; err != nil {
		return 0, err
	}
	ctx := context.Background()
	for i := range rows {
		row := &rows[i]
		var tx paymentModel.PaymentTransaction
		if err := global.GVA_DB.First(&tx, row.PaymentTransactionID).Error; err != nil {
			_ = global.GVA_DB.Model(&paymentModel.Refund{}).Where("id = ?", row.ID).
				Updates(map[string]interface{}{"status": constants.RefundStatusFailed, "attempts": maxRefundAttempts}).Error
			continue
		}
		prov := providers.Get(tx.PaymentMethod)
		if prov == nil {
			continue // cannot reconcile a method we have no provider for
		}
		release, lerr := lockPayment(ctx, row.BookingID)
		if lerr != nil {
			continue
		}
		providerRefundID, rerr := prov.Refund(ctx, tx.IntentID, &row.Amount, row.Reason)
		attempts := row.Attempts + 1
		if rerr != nil {
			updates := map[string]interface{}{"attempts": attempts}
			if attempts >= maxRefundAttempts {
				updates["status"] = constants.RefundStatusFailed
			}
			_ = global.GVA_DB.Model(&paymentModel.Refund{}).Where("id = ?", row.ID).Updates(updates).Error
			global.GVA_LOG.Warn("refund reconciliation attempt failed",
				zap.Uint("refund_id", row.ID), zap.Int("attempt", attempts), zap.Error(rerr))
			release()
			continue
		}
		_ = global.GVA_DB.Model(&paymentModel.Refund{}).Where("id = ?", row.ID).Updates(map[string]interface{}{
			"status": constants.RefundStatusRefunded, "provider_refund_id": providerRefundID, "attempts": attempts,
		}).Error
		release()
		reconciled++
	}
	return reconciled, nil
}
