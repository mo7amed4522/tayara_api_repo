package task

import (
	"github.com/mo7amed4522/tayara_api/service/booking"
	"gorm.io/gorm"
)

//@author: [mo7amed4522](https://github.com/mo7amed4522)
//@function: DocExpiryWarningTask
//@description: Cron task: notify users whose passport/ID expires within kyc.doc_expiry_warning_days (sent once per traveler + expiry date)
//@param: db(Database Objects) *gorm.DB
//@return: error

func DocExpiryWarningTask(db *gorm.DB) error {
	return guard("doc_expiry_warning", "task:doc_expiry_warning", 5*60*guardLockTTL, func(db *gorm.DB) error {
		var svc booking.BookingServices
		_, err := svc.WarnExpiringDocuments()
		return err
	})(db)
}
