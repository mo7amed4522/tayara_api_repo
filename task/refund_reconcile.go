package task

import (
	paymentService "github.com/mo7amed4522/tayara_api/service/payment"
	"gorm.io/gorm"
)

//@author: [mo7amed4522](https://github.com/mo7amed4522)
//@function: RefundReconcileTask
//@description: Cron task: retry pending provider refunds and fail them after the attempt cap
//@param: db(Database Objects) *gorm.DB
//@return: error

func RefundReconcileTask(db *gorm.DB) error {
	return guard("refund_reconcile", "task:refund_reconcile", guardLockTTL, func(db *gorm.DB) error {
		var svc paymentService.PaymentServices
		_, err := svc.ReconcileRefunds()
		return err
	})(db)
}
