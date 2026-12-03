package task

import (
	"github.com/mo7amed4522/tayara_api/global"
	supportService "github.com/mo7amed4522/tayara_api/service/support"
	"gorm.io/gorm"
)

//@author: [mo7amed4522](https://github.com/mo7amed4522)
//@function: SupportLastSeenTask
//@description: Cron task: persist buffered last_seen timestamps for online support actors
//@param: db(Database Objects) *gorm.DB
//@return: error

func SupportLastSeenTask(db *gorm.DB) error {
	return guard("support_last_seen", "task:support_last_seen", guardLockTTL, func(db *gorm.DB) error {
		if !global.GVA_CONFIG.Support.Enabled {
			return nil // feature gate off
		}
		var svc supportService.LastSeenServices
		return svc.Flush()
	})(db)
}
