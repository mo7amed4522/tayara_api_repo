package task

import (
	"github.com/mo7amed4522/tayara_api/global"
	supportService "github.com/mo7amed4522/tayara_api/service/support"
	"gorm.io/gorm"
)

//@author: [mo7amed4522](https://github.com/mo7amed4522)
//@function: SupportOutboxTask
//@description: Cron task: re-publish support messages/fanout events whose Kafka publish failed
//@param: db(Database Objects) *gorm.DB
//@return: error

func SupportOutboxTask(db *gorm.DB) error {
	return guard("support_outbox", "task:support_outbox", guardLockTTL, func(db *gorm.DB) error {
		if !global.GVA_CONFIG.Support.Enabled {
			return nil // feature gate off
		}
		var svc supportService.OutboxServices
		return svc.Sweep()
	})(db)
}
