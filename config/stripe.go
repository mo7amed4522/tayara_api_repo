package config

type Stripe struct {
	SecretKey        string   `mapstructure:"secret-key" json:"secret-key" yaml:"secret-key"`                         // secret key for Stripe API
	PublishableKey   string   `mapstructure:"publishable-key" json:"publishable-key" yaml:"publishable-key"`          // publishable key for Stripe API
	WebhookSecret    string   `mapstructure:"webhook-secret" json:"webhook-secret" yaml:"webhook-secret"`             // webhook secret for Stripe API
	Currency         string   `mapstructure:"currency" json:"currency" yaml:"currency"`                               // currency for Stripe API
	CaptureMethod    string   `mapstructure:"capture-method" json:"capture-method" yaml:"capture-method"`             // manual | automatic
	AutoCapture      bool     `mapstructure:"auto-capture" json:"auto-capture" yaml:"auto-capture"`                   // whether to automatically capture payments
	PaymentHoldHours int      `mapstructure:"payment-hold-hours" json:"payment-hold-hours" yaml:"payment-hold-hours"` // number of hours to hold payment before capture
	PaymentMethods   []string `mapstructure:"payment-methods" json:"payment-methods" yaml:"payment-methods"`          // list of payment methods to enable (e.g., card, alipay, wechat_pay)
	FeeBPS           int64    `mapstructure:"fee-bps" json:"fee-bps" yaml:"fee-bps"`                                  // fee in basis points (bps) to charge on top of the payment amount
}
