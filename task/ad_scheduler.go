package task

import (
	"github.com/mo7amed4522/tayara_api/service/engage"
	"gorm.io/gorm"
)

//@author: [mo7amed4522](https://github.com/mo7amed4522)
//@function: AdSchedulerTask
//@description: Cron task: flip ad creatives scheduled -> active at start_datetime and active -> expired at end_datetime
//@param: db(Database Objects) *gorm.DB
//@return: error

func AdSchedulerTask(db *gorm.DB) error {
	return guard("ad_scheduler", "task:ad_scheduler", guardLockTTL, func(db *gorm.DB) error {
		var svc engage.AdServices
		return svc.RunScheduler()
	})(db)
}
