package task

import (
	"time"

	"github.com/mo7amed4522/tayara_api/global"
	paymentService "github.com/mo7amed4522/tayara_api/service/payment"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

//@author: [mo7amed4522](https://github.com/mo7amed4522)
//@function: PayoutPrepareTask
//@description: Cron task: prepare payout rows on the payout.payout_schedule cadence (daily|weekly|monthly)
//@param: db(Database Objects) *gorm.DB
//@return: error

func PayoutPrepareTask(db *gorm.DB) error {
	return guard("payout_prepare", "task:payout_prepare", 5*60*guardLockTTL, func(db *gorm.DB) error {
		// The cron spec arms the job; the runtime setting decides whether *this* tick is the
		// scheduled day, so an admin can switch weekly <-> daily without a restart of the cron.
		now := time.Now()
		switch settingValue("payout_schedule", "weekly") {
		case "daily":
			// every tick
		case "monthly":
			if now.Day() != 1 {
				return nil
			}
		default: // weekly
			if now.Weekday() != time.Monday {
				return nil
			}
		}
		var svc paymentService.PaymentServices
		created, err := svc.PreparePayouts()
		if global.GVA_LOG != nil {
			global.GVA_LOG.Info("payout preparation", zap.Int("created", created), zap.Error(err))
		}
		return err
	})(db)
}
