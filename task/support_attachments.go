package task

import (
	"github.com/mo7amed4522/tayara_api/global"
	supportService "github.com/mo7amed4522/tayara_api/service/support"
	"gorm.io/gorm"
)

//@author: [mo7amed4522](https://github.com/mo7amed4522)
//@function: SupportAttachmentTask
//@description: Cron task: reject support uploads that were never linked to a message
//@param: db(Database Objects) *gorm.DB
//@return: error

func SupportAttachmentTask(db *gorm.DB) error {
	return guard("support_attachments", "task:support_attachments", guardLockTTL, func(db *gorm.DB) error {
		if !global.GVA_CONFIG.Support.Enabled {
			return nil // feature gate off
		}
		var svc supportService.AttachmentServices
		return svc.OrphanCleanup()
	})(db)
}
