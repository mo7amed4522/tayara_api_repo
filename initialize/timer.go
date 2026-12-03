package initialize

import (
	"github.com/mo7amed4522/tayara_api/global"
	"github.com/mo7amed4522/tayara_api/task"
	taskCatalog "github.com/mo7amed4522/tayara_api/task/catalog"
	"github.com/mo7amed4522/tayara_api/utils/bloom"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Timer is the ONLY scheduler wiring in the project. It reads `Timer:` from config.yaml, arms the
// GVA cron scheduler (global.GVA_Timer) with the enabled task.* functions, and runs the optional
// boot-time drains. There is no business logic here and no time.NewTicker goroutine: every
// recurring job lives in package task and gets its cadence from config.
func Timer() {
	cfg := global.GVA_CONFIG.Timer
	if !cfg.Start {
		global.GVA_LOG.Info("timer is disabled (Timer.start = false)")
		return
	}

	handlers := task.Handlers()
	jobs := taskCatalog.Jobs()

	// Boot-time work that must not be a loose goroutine in main: prime the booking-code bloom
	// filter before traffic arrives (rebuilt hourly by the bloom_rebuild task).
	for _, job := range jobs {
		if job.Key == "bloom_rebuild" && job.Active() {
			if err := bloom.InitBookingCodeFilter(); err != nil {
				global.GVA_LOG.Warn("booking code bloom init failed", zap.Error(err))
			}
		}
	}

	registered := 0
	for _, job := range jobs {
		if !job.Active() {
			global.GVA_LOG.Info("scheduled task disabled", zap.String("task", job.Key))
			continue
		}
		fn, ok := handlers[job.Key]
		if !ok {
			global.GVA_LOG.Error("scheduled task has no handler", zap.String("task", job.Key))
			continue
		}
		if _, err := global.GVA_Timer.AddTaskByFunc("tayara", job.Spec, cronFunc(fn), job.Key); err != nil {
			global.GVA_LOG.Error("failed to register scheduled task",
				zap.String("task", job.Key), zap.String("spec", job.Spec), zap.Error(err))
			continue
		}
		registered++
		global.GVA_LOG.Info("scheduled task registered", zap.String("task", job.Key), zap.String("spec", job.Spec))
	}

	// Table cleanup keeps the GVA-style `Timer.detail` contract and its own spec.
	if len(cfg.Detail) > 0 {
		spec := cfg.Spec
		if spec == "" {
			spec = "@daily"
		}
		if _, err := global.GVA_Timer.AddTaskByFunc("tayara", spec, cronFunc(task.ClearTable), "clear_table"); err != nil {
			global.GVA_LOG.Error("failed to register clear_table task", zap.Error(err))
		} else {
			registered++
		}
	}

	// Drain the backlog synchronously at boot so a restart does not wait a full period for
	// breached SLAs / expired holds. Runs after cron registration, so a slow drain cannot delay
	// the first tick beyond the spec.
	for _, job := range jobs {
		if !job.RunOnBoot || !job.Active() {
			continue
		}
		if fn, ok := handlers[job.Key]; ok {
			_ = fn(global.GVA_DB)
		}
	}

	global.GVA_LOG.Info("timer started", zap.Int("jobs", registered))
}

// cronFunc adapts a task entry point to the cron scheduler's func() signature.
func cronFunc(fn func(*gorm.DB) error) func() {
	return func() { _ = fn(global.GVA_DB) }
}

// ShutdownTimer stops the cron scheduler and waits for in-flight task goroutines to return. Call
// it from main.go with defer, after initialize.Timer().
func ShutdownTimer() {
	if global.GVA_Timer == nil {
		return
	}
	global.GVA_Timer.Close()
}
