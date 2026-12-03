package task

import (
	"github.com/mo7amed4522/tayara_api/service/booking"
	"gorm.io/gorm"
)

//@author: [mo7amed4522](https://github.com/mo7amed4522)
//@function: BookingSLATask
//@description: Cron task: apply every breached booking SLA timer (agent response, user payment, KYC, docs) through the guarded transition
//@param: db(Database Objects) *gorm.DB
//@return: error

func BookingSLATask(db *gorm.DB) error {
	return guard("booking_sla", "task:booking_sla", guardLockTTL, func(db *gorm.DB) error {
		var svc booking.BookingServices
		return svc.ProcessOverdueSLA()
	})(db)
}
