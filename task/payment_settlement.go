package task

import (
	"github.com/mo7amed4522/tayara_api/global"
	paymentService "github.com/mo7amed4522/tayara_api/service/payment"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

//@author: [mo7amed4522](https://github.com/mo7amed4522)
//@function: PaymentSettlementTask
//@description: Cron task: void expired authorizations (payment.auto_refund_before_capture) and capture completed bookings (payment.auto_capture)
//@param: db(Database Objects) *gorm.DB
//@return: error

func PaymentSettlementTask(db *gorm.DB) error {
	return guard("payment_settlement", "task:payment_settlement", guardLockTTL, func(db *gorm.DB) error {
		var svc paymentService.PaymentServices
		voided, err := svc.SettleExpiredAuthorizations()
		if err != nil {
			return err
		}
		captured, err := svc.CaptureCompletedBookings()
		if global.GVA_LOG != nil {
			global.GVA_LOG.Info("payment settlement",
				zap.Int("voided", voided), zap.Int("captured", captured), zap.Error(err))
		}
		return err
	})(db)
}
