package system

import (
	taskCatalog "github.com/mo7amed4522/tayara_api/task/catalog"
)

// ScheduledJob is a read-only view of a recurring background job. The list is generated from
// task/catalog, the same list initialize.Timer() registers from, so the admin view can never
// drift from what the scheduler actually runs.
type ScheduledJob struct {
	Name       string  `json:"name"`       // human name
	Key        string  `json:"key"`        // stable task key (Timer.jobs[].name)
	Schedule   string  `json:"schedule"`   // cron spec from config.yaml
	Enabled    bool    `json:"enabled"`    // config enabled AND feature gate open AND DB available
	AutoAction string  `json:"autoAction"` // what the task does
	LastRun    *string `json:"lastRun"`    // last completion in this process (null if never run here)
	LastError  string  `json:"lastError"`  // last error in this process ("" when the last run passed)
}

// JobRegistry returns every task in task/: name, cron cadence and the *config-driven* enabled
// flag (never hardcoded), plus the in-process last-run / last-error of each task.
func (sysConfigService SystemConfigService) JobRegistry() []ScheduledJob {
	last := taskCatalog.LastRuns()
	out := make([]ScheduledJob, 0, len(taskCatalog.Jobs()))
	for _, job := range taskCatalog.Jobs() {
		row := ScheduledJob{
			Name:       job.Name,
			Key:        job.Key,
			Schedule:   job.Spec,
			Enabled:    job.Active(),
			AutoAction: job.Description,
		}
		if st, ok := last[job.Key]; ok {
			if st.LastRun != nil {
				v := st.LastRun.Format("2006-01-02 15:04:05")
				row.LastRun = &v
			}
			row.LastError = st.LastError
		}
		out = append(out, row)
	}
	return out
}
