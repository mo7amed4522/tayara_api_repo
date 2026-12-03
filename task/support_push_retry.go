package task

import (
	"github.com/mo7amed4522/tayara_api/global"
	supportPush "github.com/mo7amed4522/tayara_api/service/support/push"
	"gorm.io/gorm"
)

//@author: [mo7amed4522](https://github.com/mo7amed4522)
//@function: SupportPushRetryTask
//@description: Cron task: re-attempt failed support push dispatches until the attempt cap
//@param: db(Database Objects) *gorm.DB
//@return: error

func SupportPushRetryTask(db *gorm.DB) error {
	return guard("support_push_retry", "task:support_push_retry", guardLockTTL, func(db *gorm.DB) error {
		// cleanly skip when the push feature is disabled — no work, no error
		if !global.GVA_CONFIG.Support.Enabled || !global.GVA_CONFIG.Support.Push.Enabled {
			return nil
		}
		var svc supportPush.PushServices
		return svc.RetryFailed()
	})(db)
}
