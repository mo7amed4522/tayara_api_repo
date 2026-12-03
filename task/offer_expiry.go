package task

import (
	"github.com/mo7amed4522/tayara_api/service/booking"
	"gorm.io/gorm"
)

//@author: [mo7amed4522](https://github.com/mo7amed4522)
//@function: OfferExpiryTask
//@description: Cron task: expire active booking offers whose expires_at has passed
//@param: db(Database Objects) *gorm.DB
//@return: error

func OfferExpiryTask(db *gorm.DB) error {
	return guard("offer_expiry", "task:offer_expiry", guardLockTTL, func(db *gorm.DB) error {
		var svc booking.BookingServices
		return svc.ExpireOffers()
	})(db)
}
