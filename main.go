package main

import (
	"fmt"

	"github.com/mo7amed4522/tayara_api/core"
	"github.com/mo7amed4522/tayara_api/global"
	"github.com/mo7amed4522/tayara_api/initialize"
	"github.com/mo7amed4522/tayara_api/utils"
	"github.com/mo7amed4522/tayara_api/utils/signedurl"
	_ "go.uber.org/automaxprocs"
	"go.uber.org/zap"
)

//go:generate go env -w GO111MODULE=on
//go:generate go env -w GOPROXY=https://goproxy.cn,direct
//go:generate go mod tidy
//go:generate go mod download

// @title						Tayara Swagger API Interface Documentation
// @version					v2.7.7
// @description				Full-stack development basic platform using gin for extremely fast development
// @securityDefinitions.apikey	ApiKeyAuth
// @in							header
// @name						x-token
// @BasePath					/
func main() {
	global.GVA_VP = core.Viper() // Initialize Viper
	initialize.OtherInit()
	global.GVA_LOG = core.Zap() // Initialize zap log library
	zap.ReplaceGlobals(global.GVA_LOG)

	// Security guard: require a strong JWT signing key outside local dev so a weak or
	// default key (e.g. the committed "tayar") can never be deployed silently. initdb
	// replaces the key with a random UUID on first run; this catches deployments that
	// skip that step and would otherwise mint forgeable admin/user/agent tokens.
	if err := validateJWTSigningKey(); err != nil {
		panic(err)
	}
	// Fail closed when AES_KEY is missing or the wrong length: the process must not
	// start with a placeholder or empty AES key.
	utils.MustLoadAESKey()
	// PH1-7: document download links are HMAC-signed. A missing SIGNED_URL_KEY stops the
	// boot outside local/develop instead of falling back to a shared placeholder secret.
	signedurl.MustLoadKey()
	initialize.Firebase()
	global.GVA_DB = initialize.Gorm() // Initialize MySQL for Tayara project
	initialize.Timer()                // Initialize cron (global.GVA_Timer)
	// Cron shutdown is part of the same wiring: stop the scheduler before the DB connection closes
	// so in-flight sweeps finish against a live database.
	defer initialize.ShutdownTimer()
	utils.Init()
	initialize.Redis()
	initialize.Support() // Kafka transport + SSE fanout (non-fatal; boot continues without a broker)
	defer initialize.ShutdownSupport()
	initialize.DBList()
	// MongoDB (qmgo) powers the payment ledger. Non-fatal: the app still boots if Mongo is
	// not configured, but payment lifecycle relies on it, so it must be up in production.
	if err := initialize.Mongo.Initialization(); err != nil {
		global.GVA_LOG.Error("mongodb initialization failed", zap.Error(err))
	}
	if global.GVA_DB != nil {
		initialize.RegisterTables() // Initialize tables
		initialize.InitializeData() // Initialize data
		// Close database connection before program ends
		db, _ := global.GVA_DB.DB()
		defer db.Close()
	}
	core.RunWindowsServer()
}

// validateJWTSigningKey rejects weak/known-default JWT signing keys outside local dev.
// It covers all three token families: the admin key plus the customer and agent keys
// introduced by PH1-2. An unset per-domain key would silently fall back to an empty
// HMAC secret, so it must stop the boot outside local dev.
func validateJWTSigningKey() error {
	keys := []struct {
		name  string
		value string
	}{
		{"JWT signing key", global.GVA_CONFIG.JWT.SigningKey},
		{"JWT customer signing key", global.GVA_CONFIG.JWT.CustomerSigningKey},
		{"JWT agent signing key", global.GVA_CONFIG.JWT.AgentSigningKey},
	}
	env := global.GVA_CONFIG.System.Env
	local := env == "" || env == "local" || env == "debug"
	for _, k := range keys {
		if len(k.value) >= 32 {
			continue
		}
		if local {
			global.GVA_LOG.Warn(k.name+" is weak (%d chars); set a key >= 32 chars in production", zap.Int("length", len(k.value)))
			continue
		}
		return fmt.Errorf("%s is too weak (%d chars): configure a key >= 32 chars for production", k.name, len(k.value))
	}
	return nil
}
