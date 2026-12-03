package core

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/mo7amed4522/tayara_api/core/internal"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"

	"github.com/mo7amed4522/tayara_api/global"
)

// Viper //
// CONFIG_FILE > Command line > GVA_CONFIG > mode default
// Author [mo7amed4522](https://github.com/mo7amed4522)
func Viper(path ...string) *viper.Viper {
	var config string

	if len(path) == 0 {
		var commandLineConfig string
		flag.StringVar(&commandLineConfig, "c", "", "choose config file.")
		flag.Parse()
		var source string
		config, source = resolveConfigPath(
			commandLineConfig,
			os.Getenv("CONFIG_FILE"),
			os.Getenv(internal.ConfigEnv),
			gin.Mode(),
		)
		fmt.Printf("You are using %s, the path of config is %s\n", source, config)
	} else { // The first value of the variable parameter passed by the function is assigned to config
		config = path[0]
		fmt.Printf("You are using the func Viper() passed value, the path of config is %s\n", config)
	}

	v := viper.New()
	v.SetConfigFile(config)
	v.SetConfigType("yaml")
	localConfig := "config.local.yaml"

	// Read the raw file and expand ${VAR}/${VAR:-default} from the environment before
	// unmarshalling, so secrets can be injected via env vars without committing them.
	// The ignored local overlay is merged afterward for machine-specific settings.
	if err := readConfigFiles(v, config, localConfig); err != nil {
		panic(fmt.Errorf("Fatal error config file: %s \n", err))
	}
	v.WatchConfig()

	v.OnConfigChange(func(e fsnotify.Event) {
		fmt.Println("config file changed:", e.Name)
		if err := readConfigFiles(v, config, localConfig); err != nil {
			fmt.Println("config reload failed:", err)
			return
		}
		if uerr := v.Unmarshal(&global.GVA_CONFIG); uerr != nil {
			fmt.Println(uerr)
		}
	})
	if err := v.Unmarshal(&global.GVA_CONFIG); err != nil {
		panic(err)
	}

	// root adaptability, find the corresponding migration location based on the root location, ensure the root path is valid
	global.GVA_CONFIG.AutoCode.Root, _ = filepath.Abs("..")
	return v
}

func resolveConfigPath(commandLineConfig, configFileEnv, legacyConfigEnv, mode string) (string, string) {
	if configFileEnv != "" {
		return configFileEnv, "the CONFIG_FILE environment variable"
	}
	if commandLineConfig != "" {
		return commandLineConfig, "the -c command line parameter"
	}
	if legacyConfigEnv != "" {
		return legacyConfigEnv, "the " + internal.ConfigEnv + " environment variable"
	}

	switch mode {
	case gin.DebugMode:
		return internal.ConfigDefaultFile, "the " + mode + " environment name in gin mode"
	case gin.ReleaseMode:
		return internal.ConfigReleaseFile, "the " + mode + " environment name in gin mode"
	case gin.TestMode:
		return internal.ConfigTestFile, "the " + mode + " environment name in gin mode"
	default:
		return internal.ConfigDefaultFile, "the default config path"
	}
}

func readConfigFiles(v *viper.Viper, configPath, localConfigPath string) error {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return fmt.Errorf("read config file %s: %w", configPath, err)
	}
	if err := v.ReadConfig(bytes.NewReader([]byte(expandEnv(string(data))))); err != nil {
		return fmt.Errorf("parse config file %s: %w", configPath, err)
	}

	if filepath.Clean(configPath) == filepath.Clean(localConfigPath) {
		return nil
	}

	data, err = os.ReadFile(localConfigPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read local config file %s: %w", localConfigPath, err)
	}
	if err := v.MergeConfig(bytes.NewReader([]byte(expandEnv(string(data))))); err != nil {
		return fmt.Errorf("parse local config file %s: %w", localConfigPath, err)
	}
	return nil
}
