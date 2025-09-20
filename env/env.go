package env

import (
	"os"
)

// set value from enviroment , or set defaul value
func CheckEnv(envString, defaultValue string) string {
	res := os.Getenv(envString)
	if res == "" {
		return defaultValue
	}
	return res
}
