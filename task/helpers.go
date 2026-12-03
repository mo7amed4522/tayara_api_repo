package task

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/mo7amed4522/tayara_api/global"
	"github.com/mo7amed4522/tayara_api/model/base"
	taskCatalog "github.com/mo7amed4522/tayara_api/task/catalog"
	"github.com/mo7amed4522/tayara_api/utils"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// guardLockTTL is how long a task holds its distributed lock. It must stay below the shortest
// task interval so a crashed replica's lock expires before the next tick.
const guardLockTTL = 25 * time.Second

// guard wraps a task body with the cross-cutting concerns every recurring task needs:
//
//   - panic recovery: one failing task must never take the process down;
//   - DB guard: skip cleanly (log + nil) when MySQL is not initialized;
//   - distributed lock (utils.TryLock): only one replica runs a given sweep per tick;
//   - logging: info on start/finish, warn/error on failure.
//
// The cron scheduler (global.GVA_Timer) owns cadence; there are no tickers or goroutines here.
func guard(name, lockKey string, ttl time.Duration, fn func(*gorm.DB) error) func(*gorm.DB) error {
	return func(db *gorm.DB) (err error) {
		log := global.GVA_LOG
		if log != nil {
			log.Info("task start", zap.String("task", name))
		}
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("task %s panicked: %v", name, r)
				if log != nil {
					log.Error("task panic recovered", zap.String("task", name), zap.Any("panic", r), zap.Stack("stack"))
				}
			}
		}()
		if db == nil {
			if log != nil {
				log.Info("task skipped: db not initialized", zap.String("task", name))
			}
			return nil
		}
		release, ok := utils.TryLock(context.Background(), lockKey, ttl)
		if !ok {
			if log != nil {
				log.Info("task skipped: another replica holds the lock", zap.String("task", name))
			}
			return nil
		}
		defer release()

		err = fn(db)
		taskCatalog.RecordRun(name, time.Now(), err)
		if err != nil {
			if log != nil {
				log.Warn("task failed", zap.String("task", name), zap.Error(err))
			}
			return err
		}
		if log != nil {
			log.Info("task finished", zap.String("task", name))
		}
		return nil
	}
}

// settingValue reads a runtime System Setting (seeded from the `travel` config at init) and falls
// back to the supplied default. Runtime overrides always win over deploy-time config.
func settingValue(key, fallback string) string {
	if global.GVA_DB == nil {
		return fallback
	}
	var s base.SystemSetting
	if err := global.GVA_DB.Where("`key` = ? AND is_active = ?", key, true).First(&s).Error; err != nil {
		return fallback
	}
	if s.Value == "" {
		return fallback
	}
	return s.Value
}

// settingInt reads an integer System Setting with a fallback.
func settingInt(key string, fallback int) int {
	v, err := strconv.Atoi(settingValue(key, strconv.Itoa(fallback)))
	if err != nil || v < 0 {
		return fallback
	}
	return v
}

// settingBool reads a boolean System Setting with a fallback.
func settingBool(key string, fallback bool) bool {
	v, err := strconv.ParseBool(settingValue(key, strconv.FormatBool(fallback)))
	if err != nil {
		return fallback
	}
	return v
}
