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

	if err := validateJWTSigningKey(); err != nil {
		panic(err)
	}
	utils.MustLoadAESKey(global.GVA_VP.GetString("security.aes-key"))
	signedurl.MustLoadKey()
	initialize.Firebase()
	global.GVA_DB = initialize.Gorm() // Initialize MySQL for Tayara project
	initialize.Timer()                // Initialize cron (global.GVA_Timer)
	defer initialize.ShutdownTimer()
	utils.Init()
	initialize.Redis()
	initialize.Support() // Kafka transport + SSE fanout (non-fatal; boot continues without a broker)
	defer initialize.ShutdownSupport()
	initialize.DBList()
	if err := initialize.Mongo.Initialization(); err != nil {
		global.GVA_LOG.Error("mongodb initialization failed", zap.Error(err))
	}
	if global.GVA_DB != nil {
		initialize.RegisterTables() // Initialize tables
		initialize.InitializeData() // Initialize data
		db, _ := global.GVA_DB.DB() // Close database connection (defer close)
		defer db.Close()            // Close database connection (defer close)
	}
	core.RunWindowsServer()
}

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
