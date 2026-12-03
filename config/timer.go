package config

// TimerConfig is the single scheduler configuration (`Timer:` in config.yaml). It replaces the
// per-job goroutines that used to live in initialize/timer.go: `start` arms the cron, `spec` is
// the default spec for the table-cleanup job, `detail` is the table-cleanup list, and `jobs` is
// the parallel registry of every recurring business task.
//
// `jobs[].enabled` is the single source of truth: initialize.Timer() uses it to decide whether to
// register the task, and the admin job registry reads the same list, so the two cannot drift.
type TimerConfig struct {
	Start  bool          `mapstructure:"start" json:"start" yaml:"start"`
	Spec   string        `mapstructure:"spec" json:"spec" yaml:"spec"`
	Detail []TimerDetail `mapstructure:"detail" json:"detail" yaml:"detail"`
	Jobs   []TimerJob    `mapstructure:"jobs" json:"jobs" yaml:"jobs"`
}

// TimerDetail is one table-cleanup entry for task.ClearTable.
type TimerDetail struct {
	TableName    string `mapstructure:"tableName" json:"tableName" yaml:"tableName"`
	CompareField string `mapstructure:"compareField" json:"compareField" yaml:"compareField"`
	Interval     int    `mapstructure:"interval" json:"interval" yaml:"interval"` // days to keep
}

// TimerJob overrides the built-in defaults for one recurring task. Name is the stable task key
// (see task/catalog) used to match the entry to its Go function.
type TimerJob struct {
	Name      string `mapstructure:"name" json:"name" yaml:"name"`
	Spec      string `mapstructure:"spec" json:"spec" yaml:"spec"`
	Enabled   bool   `mapstructure:"enabled" json:"enabled" yaml:"enabled"`
	RunOnBoot bool   `mapstructure:"run-on-boot" json:"run-on-boot" yaml:"run-on-boot"`
}
