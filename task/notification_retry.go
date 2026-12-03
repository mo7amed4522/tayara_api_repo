package task

import (
	"github.com/mo7amed4522/tayara_api/service/engage"
	"gorm.io/gorm"
)

//@author: [mo7amed4522](https://github.com/mo7amed4522)
//@function: NotificationRetryTask
//@description: Cron task: retry pending notifications on enabled channels until the attempt cap
//@param: db(Database Objects) *gorm.DB
//@return: error

func NotificationRetryTask(db *gorm.DB) error {
	return guard("notification_retry", "task:notification_retry", guardLockTTL, func(db *gorm.DB) error {
		_, err := (engage.NotificationServices{}).RetryPending()
		return err
	})(db)
}
