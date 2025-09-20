package api

import (
	"github.com/gorilla/mux"
)

// Init регистрирует все API обработчики в роутере
func Init(router *mux.Router) {
	router.HandleFunc("/api/tasks", TasksHandler).Methods("GET")
	router.HandleFunc("/api/nextdate", NextDateHandler).Methods("GET")
	router.HandleFunc("/api/task", AddTaskHandler).Methods("POST")
	router.HandleFunc("/api/task", GetTaskHandler).Methods("GET")
	router.HandleFunc("/api/task", UpdateTaskHandler).Methods("PUT")
	router.HandleFunc("/api/task", DeleteTaskHandler).Methods("DELETE")
	router.HandleFunc("/api/task/done", DoneTaskHandler).Methods("POST")
}
