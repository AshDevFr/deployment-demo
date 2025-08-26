package version

import (
	"fmt"
)

const (
	Development string = "development"
	Production  string = "production"
)

var (
	Version   string
	Build     string
	BuildTime string
	BuildEnv  string = Development
)

func Print() {
	fmt.Println(String())
}

func String() string {
	return fmt.Sprintf(
		"Version: %s\nBuild: %s\nBuild Time: %s\nBuild Env: %s",
		Version,
		Build,
		BuildTime,
		BuildEnv,
	)
}

// Info returns version information as a struct for templating
type Info struct {
	Version   string
	Build     string
	BuildTime string
	BuildEnv  string
	Database  map[string]interface{} `json:"database,omitempty"`
}

func GetInfo() Info {
	return Info{
		Version:   getValueOrDefault(Version, "unknown"),
		Build:     getValueOrDefault(Build, "unknown"),
		BuildTime: getValueOrDefault(BuildTime, "unknown"),
		BuildEnv:  BuildEnv,
	}
}

func getValueOrDefault(value, defaultValue string) string {
	if value == "" {
		return defaultValue
	}
	return value
}
