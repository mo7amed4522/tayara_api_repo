package config

import (
	"path/filepath"
	"strings"
)

type Autocode struct {
	Web    string `mapstructure:"web" json:"web" yaml:"web"`             // web root path, e.g., "web" or "web/"
	Root   string `mapstructure:"root" json:"root" yaml:"root"`          // root path for autocode generation, e.g., "../" or "./"
	Server string `mapstructure:"server" json:"server" yaml:"server"`    // server path for autocode generation, e.g., "server" or "server/"
	Module string `mapstructure:"module" json:"module" yaml:"module"`    // module name for autocode generation, e.g., "github.com/username/projectname"
	AiPath string `mapstructure:"ai-path" json:"ai-path" yaml:"ai-path"` // path for AI code generation, e.g., "ai" or "ai/"
}

func (a *Autocode) WebRoot() string {
	webs := strings.Split(a.Web, "/")
	if len(webs) == 0 {
		webs = strings.Split(a.Web, "\\")
	}
	return filepath.Join(webs...)
}
