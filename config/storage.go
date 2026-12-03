package config

// StorageConfig groups storage/download policy that is not provider-specific.
type StorageConfig struct {
	SignedURLTTLSeconds int `mapstructure:"signed-url-ttl-seconds" json:"signed-url-ttl-seconds" yaml:"signed-url-ttl-seconds"`
}
