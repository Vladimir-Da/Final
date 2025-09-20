package api

import (
	"encoding/json"
	"net/http"
	"time"
)

const dateformat = "20060102"
const limit = 50
const DBdateFormat = "02.01.2006"

func writeJson(w http.ResponseWriter, code int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(code)
	jsonData, _ := json.Marshal(data)
	w.Write(jsonData)
}
func NormalizeDate(t time.Time) time.Time {
	loc := time.UTC
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, loc)
}
