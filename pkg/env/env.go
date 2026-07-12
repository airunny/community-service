package env

import (
	"fmt"
	"os"
	"strings"
)

const (
	ModeName       = "ENV"
	ServiceNameKey = "SERVICE_NAME"
)

const (
	DevMode  = "dev"
	TestMode = "test"
	ProdMode = "prod"
)

var mode = DevMode

func init() {
	SetMode(os.Getenv(ModeName))
}

func SetMode(value string) {
	switch strings.ToLower(value) {
	case DevMode:
		mode = DevMode
	case TestMode:
		mode = TestMode
	case ProdMode:
		mode = ProdMode
	}
	fmt.Printf("Running in \"%v\" mode. \n", mode)
	fmt.Println("- using env:   export ENV=prod")
	fmt.Println("- using code:  env.SetEnv(env.ProdMode)")
	fmt.Println()
}

func Mode() string {
	return mode
}

func GetServiceName() string {
	return os.Getenv(ServiceNameKey)
}
