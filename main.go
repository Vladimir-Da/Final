package main

import (
	"Final/env"
	"Final/pkg/api"
	"Final/pkg/db"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

const envPort = "TODO_PORT"
const defaultPort = "7540"
const defaulDbFile = "scheduler.db"
const webDir = "./web"

func main() {
	//Db init
	err := db.Init(defaulDbFile)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	//Router init
	router := mux.NewRouter()
	//Hendlers init
	api.Init(router)
	//static user interface init
	router.PathPrefix("/").Handler(http.FileServer(http.Dir(webDir)))
	//check env port
	port := env.CheckEnv(envPort, defaultPort)
	//start server
	log.Printf("Server starting on port %s", port)
	err = http.ListenAndServe(":"+port, router)
	if err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
