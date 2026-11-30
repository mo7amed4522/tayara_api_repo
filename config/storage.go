package config

// StorageConfig groups storage/download policy that is not provider-specific.
type StorageConfig struct {
	// SignedURLTTLSeconds is the lifetime of a gated document download link.
	// Zero means the built-in default (300s / 5 minutes).
	SignedURLTTLSeconds int `mapstructure:"signed-url-ttl-seconds" json:"signed-url-ttl-seconds" yaml:"signed-url-ttl-seconds"`
}
