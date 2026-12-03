package task

import (
	recommendationService "github.com/mo7amed4522/tayara_api/service/recommendation"
	"gorm.io/gorm"
)

//@author: [mo7amed4522](https://github.com/mo7amed4522)
//@function: RecommendationRefreshTask
//@description: Cron task: rebuild each enabled recommendation placement whose per-placement RefreshCron elapsed (per-placement lock stays in the engine)
//@param: db(Database Objects) *gorm.DB
//@return: error

func RecommendationRefreshTask(db *gorm.DB) error {
	return guard("recommendation_refresh", "task:recommendation_refresh", guardLockTTL, func(db *gorm.DB) error {
		var svc recommendationService.RecommendationServices
		return svc.GenerateDue()
	})(db)
}
