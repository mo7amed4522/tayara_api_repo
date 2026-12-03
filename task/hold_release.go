package task

import (
	"github.com/mo7amed4522/tayara_api/service/booking"
	"gorm.io/gorm"
)

//@author: [mo7amed4522](https://github.com/mo7amed4522)
//@function: HoldReleaseTask
//@description: Cron task: move awaiting-payment bookings past their reservation hold window to price_expired
//@param: db(Database Objects) *gorm.DB
//@return: error

func HoldReleaseTask(db *gorm.DB) error {
	return guard("hold_release", "task:hold_release", guardLockTTL, func(db *gorm.DB) error {
		var svc booking.BookingServices
		return svc.ReleaseExpiredHolds()
	})(db)
}
