package task

import (
	"github.com/mo7amed4522/tayara_api/global"
	supportService "github.com/mo7amed4522/tayara_api/service/support"
	"gorm.io/gorm"
)

//@author: [mo7amed4522](https://github.com/mo7amed4522)
//@function: SupportPresenceTask
//@description: Cron task: repair presence rows whose TTL passed (killed process leftovers)
//@param: db(Database Objects) *gorm.DB
//@return: error

func SupportPresenceTask(db *gorm.DB) error {
	return guard("support_presence", "task:support_presence", guardLockTTL, func(db *gorm.DB) error {
		if !global.GVA_CONFIG.Support.Enabled {
			return nil // feature gate off: nothing to sweep
		}
		var svc supportService.PresenceServices
		return svc.SweepExpired()
	})(db)
}
