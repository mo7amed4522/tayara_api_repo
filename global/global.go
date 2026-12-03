package global

import (
	"fmt"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/mo7amed4522/tayara_api/config"
	"github.com/mo7amed4522/tayara_api/utils/timer"
	"github.com/qiniu/qmgo"

	"github.com/songzhibin97/gkit/cache/local_cache"

	"golang.org/x/sync/singleflight"

	"go.uber.org/zap"

	"github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

var (
	GVA_DB                  *gorm.DB                                                 // Global database connection
	GVA_DBList              map[string]*gorm.DB                                      // Global database connection list
	GVA_REDIS               redis.UniversalClient                                    // Global Redis client
	GVA_REDISList           map[string]redis.UniversalClient                         // Global Redis client list
	GVA_MONGO               *qmgo.QmgoClient                                         // Global MongoDB client
	GVA_CONFIG              config.Server                                            // Global configuration
	GVA_VP                  *viper.Viper                                             // Global Viper instance for configuration management
	GVA_LOG                 *zap.Logger                                              // Global logger
	GVA_Timer               timer.Timer                      = timer.NewTimerTask()  // Global timer for scheduled tasks
	GVA_Concurrency_Control                                  = &singleflight.Group{} // Global concurrency control group
	GVA_ROUTERS             gin.RoutesInfo                                           // Global router information
	GVA_ACTIVE_DBNAME       *string                                                  // Global active database name
	BlackCache              local_cache.Cache                                        // Global local cache for blacklisting
	lock                    sync.RWMutex                                             // Read-write lock for thread-safe access to global variables
)

// GetGlobalDBByDBName Retrieves databases from the database list by name
func GetGlobalDBByDBName(dbname string) *gorm.DB {
	lock.RLock()
	defer lock.RUnlock()
	return GVA_DBList[dbname]
}

// MustGetGlobalDBByDBName Retrieve the database by name; panic if it does not exist.
func MustGetGlobalDBByDBName(dbname string) *gorm.DB {
	lock.RLock()
	defer lock.RUnlock()
	db, ok := GVA_DBList[dbname]
	if !ok || db == nil {
		panic("db no init")
	}
	return db
}

func GetRedis(name string) redis.UniversalClient {
	redis, ok := GVA_REDISList[name]
	if !ok || redis == nil {
		panic(fmt.Sprintf("redis `%s` no init", name))
	}
	return redis
}
