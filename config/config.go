package config

type Server struct {
	JWT          JWT             `mapstructure:"jwt" json:"jwt" yaml:"jwt"`                               // JWT configuration
	Zap          Zap             `mapstructure:"zap" json:"zap" yaml:"zap"`                               // Zap logging configuration
	Redis        Redis           `mapstructure:"redis" json:"redis" yaml:"redis"`                         // Redis configuration
	RedisList    []Redis         `mapstructure:"redis-list" json:"redis-list" yaml:"redis-list"`          // List of Redis configurations for multiple instances
	Mongo        Mongo           `mapstructure:"mongo" json:"mongo" yaml:"mongo"`                         // MongoDB configuration
	Email        Email           `mapstructure:"email" json:"email" yaml:"email"`                         // Email configuration
	System       System          `mapstructure:"system" json:"system" yaml:"system"`                      // System configuration
	Captcha      Captcha         `mapstructure:"captcha" json:"captcha" yaml:"captcha"`                   // Captcha configuration
	AutoCode     Autocode        `mapstructure:"autocode" json:"autocode" yaml:"autocode"`                // Auto code generation configuration
	Mysql        Mysql           `mapstructure:"mysql" json:"mysql" yaml:"mysql"`                         // MySQL configuration
	Mssql        Mssql           `mapstructure:"mssql" json:"mssql" yaml:"mssql"`                         // Microsoft SQL Server configuration
	Pgsql        Pgsql           `mapstructure:"pgsql" json:"pgsql" yaml:"pgsql"`                         // PostgreSQL configuration
	Oracle       Oracle          `mapstructure:"oracle" json:"oracle" yaml:"oracle"`                      // Oracle database configuration
	Sqlite       Sqlite          `mapstructure:"sqlite" json:"sqlite" yaml:"sqlite"`                      // SQLite configuration
	DBList       []SpecializedDB `mapstructure:"db-list" json:"db-list" yaml:"db-list"`                   // List of specialized database configurations for multiple instances
	Local        Local           `mapstructure:"local" json:"local" yaml:"local"`                         // Local storage configuration
	Qiniu        Qiniu           `mapstructure:"qiniu" json:"qiniu" yaml:"qiniu"`                         // Qiniu cloud storage configuration
	AliyunOSS    AliyunOSS       `mapstructure:"aliyun-oss" json:"aliyun-oss" yaml:"aliyun-oss"`          // Aliyun OSS cloud storage configuration
	HuaWeiObs    HuaWeiObs       `mapstructure:"hua-wei-obs" json:"hua-wei-obs" yaml:"hua-wei-obs"`       // Huawei OBS cloud storage configuration
	TencentCOS   TencentCOS      `mapstructure:"tencent-cos" json:"tencent-cos" yaml:"tencent-cos"`       // Tencent COS cloud storage configuration
	AwsS3        AwsS3           `mapstructure:"aws-s3" json:"aws-s3" yaml:"aws-s3"`                      // AWS S3 cloud storage configuration
	CloudflareR2 CloudflareR2    `mapstructure:"cloudflare-r2" json:"cloudflare-r2" yaml:"cloudflare-r2"` // Cloudflare R2 cloud storage configuration
	Minio        Minio           `mapstructure:"minio" json:"minio" yaml:"minio"`                         // MinIO cloud storage configuration
	Excel        Excel           `mapstructure:"excel" json:"excel" yaml:"excel"`                         // Excel configuration
	DiskList     []DiskList      `mapstructure:"disk-list" json:"disk-list" yaml:"disk-list"`             // List of disk configurations for multiple instances
	Cors         CORS            `mapstructure:"cors" json:"cors" yaml:"cors"`                            // CORS configuration
	Task         Task            `mapstructure:"task" json:"task" yaml:"task"`                            // Task scheduling configuration
	Timer        TimerConfig     `mapstructure:"Timer" json:"Timer" yaml:"Timer"`                         // Timer configuration
	Merch1       Merch           `mapstructure:"merch1" json:"merch1" yaml:"merch1"`                      // Merchant 1 configuration
	Merch2       Merch           `mapstructure:"merch2" json:"merch2" yaml:"merch2"`                      // Merchant 2 configuration
	Merch3       Merch           `mapstructure:"merch3" json:"merch3" yaml:"merch3"`                      // Merchant 3 configuration
	OrderPay     OrderPay        `mapstructure:"orderPay" json:"orderPay" yaml:"orderPay"`                // Order payment configuration
	Stripe       Stripe          `mapstructure:"stripe" json:"stripe" yaml:"stripe"`                      // Stripe payment configuration
	Google       Google          `mapstructure:"google" json:"google" yaml:"google"`                      // Google services configuration
	Firebase     Firebase        `mapstructure:"firebase" json:"firebase" yaml:"firebase"`                // Firebase configuration
	Travel       Travel          `mapstructure:"travel" json:"travel" yaml:"travel"`                      // Travel-related configuration
	Payment      Payment         `mapstructure:"payment" json:"payment" yaml:"payment"`                   // Payment configuration
	Support      SupportConfig   `mapstructure:"support" json:"support" yaml:"support"`                   // Support system configuration
	LLM          LLM             `mapstructure:"llm" json:"llm" yaml:"llm"`                               // Large Language Model configuration
	Storage      StorageConfig   `mapstructure:"storage" json:"storage" yaml:"storage"`                   // Storage configuration
}
type OrderPay struct {
	PayHost string `mapstructure:"payHost" json:"payHost" yaml:"payHost"` // Payment host URL
}

/*
task:

	  payout:
		jobtime: 5  # Unit: minutes

merch1:

	userName: paymer01
	loginName: zhangsan
	loginpwd: 123456
	queryOrderUrl: http://baidu.com  # //Domain and port
	loginUrl: : http://baidu.com  # //Domain and port

merch2:

	userName: paymer02
	loginName: zhangsan
	loginpwd: 123456
	queryOrderUrl: http://baidu.com
	loginUrl: : http://baidu.com

merch3:

	userName: paymer03
	loginName: zhangsan
	loginpwd: 123456
	queryOrderUrl: http://baidu.com
	loginUrl: : http://baidu.com
*/

type Task struct {
	Payout Payout `mapstructure:"payout" json:"payout" yaml:"payout"`
}

type Payout struct {
	JobTime int `mapstructure:"jobtime" json:"jobtime" yaml:"jobtime"`
}

type Merch struct {
	UserName      string `mapstructure:"userName" json:"userName" yaml:"userName"`
	LoginName     string `mapstructure:"loginName" json:"loginName" yaml:"loginName"`
	LoginPwd      string `mapstructure:"loginpwd" json:"loginpwd" yaml:"loginpwd"`
	QueryOrderUrl string `mapstructure:"queryOrderUrl" json:"queryOrderUrl" yaml:"queryOrderUrl"`
	LoginUrl      string `mapstructure:"loginUrl" json:"loginUrl" yaml:"loginUrl"`
}
