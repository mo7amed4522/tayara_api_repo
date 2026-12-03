package initialize

import (
	"github.com/mo7amed4522/tayara_api/global"
	"github.com/mo7amed4522/tayara_api/task"
	taskCatalog "github.com/mo7amed4522/tayara_api/task/catalog"
	"github.com/mo7amed4522/tayara_api/utils/bloom"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func Timer() {
	cfg := global.GVA_CONFIG.Timer
	if !cfg.Start {
		global.GVA_LOG.Info("timer is disabled (Timer.start = false)")
		return
	}

	handlers := task.Handlers()
	jobs := taskCatalog.Jobs()
	for _, job := range jobs {
		if job.Key == "bloom_rebuild" && job.Active() {
			if err := bloom.InitBookingCodeFilter(); err != nil {
				global.GVA_LOG.Warn("booking code bloom init failed", zap.Error(err))
			}
		}
	}
	registered := 0
	for _, job := range jobs {
		if !job.Enabled {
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

func ShutdownTimer() {
	if global.GVA_Timer == nil {
		return
	}
	global.GVA_Timer.Close()
}
