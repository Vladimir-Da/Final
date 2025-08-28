package main

import (
	env "final/utilis"
	"log"
	"net/http"
	"os"
)

const defaultPort = "7540"

// set port from enviroment , or set defaul value(7540)
func GetOrDefault(envString, defaultPort string) string {
	port := os.Getenv(envString)
	if port == "" {
		return defaultPort
	}
	return port
}

func main() {
	port := env.CheckEnv("TODO_PORT", defaultPort)
	webDir := "./web"
	http.Handle("/", http.FileServer(http.Dir(webDir)))
	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatalf("Error, can't start server: %v", err)
	}

}
