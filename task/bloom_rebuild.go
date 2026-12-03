package task

import (
	"errors"

	"github.com/mo7amed4522/tayara_api/utils/bloom"
	"gorm.io/gorm"
)

//@author: [mo7amed4522](https://github.com/mo7amed4522)
//@function: BloomRebuildTask
//@description: Cron task: rebuild the booking-code bloom filter so exact-code lookups stay accurate
//@param: db(Database Objects) *gorm.DB
//@return: error

// Decision (SCHEDULED_JOBS 2.11): wire the filter, do not delete the package. The boot init lives
// in initialize.Timer(); this task only rebuilds, so no goroutine/ticker is created here (the old
// StartAutoRebuild spawned one — it is deliberately not used).
func BloomRebuildTask(db *gorm.DB) error {
	return guard("bloom_rebuild", "task:bloom_rebuild", 30*60*guardLockTTL, func(db *gorm.DB) error {
		if bloom.BookingCodeFilter == nil {
			return bloom.InitBookingCodeFilter()
		}
		if err := bloom.RebuildBookingCodeFilter(); err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		return nil
	})(db)
}
