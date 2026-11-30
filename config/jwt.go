package config

type JWT struct {
	SigningKey  string `mapstructure:"signing-key" json:"signing-key" yaml:"signing-key"`    // JWT signature (system/admin domain)
	ExpiresTime string `mapstructure:"expires-time" json:"expires-time" yaml:"expires-time"` // Expiration time
	BufferTime  string `mapstructure:"buffer-time" json:"buffer-time" yaml:"buffer-time"`    // Buffer time
	Issuer      string `mapstructure:"issuer" json:"issuer" yaml:"issuer"`                   // Issuer
	// CustomerSigningKey signs end-user (X-token) credentials. It must differ from
	// SigningKey so a customer token can never be verified by the admin or agent parser.
	CustomerSigningKey string `mapstructure:"customer-signing-key" json:"customer-signing-key" yaml:"customer-signing-key"`
	// AgentSigningKey signs travel-agent (A-token) credentials.
	AgentSigningKey string `mapstructure:"agent-signing-key" json:"agent-signing-key" yaml:"agent-signing-key"`
}
