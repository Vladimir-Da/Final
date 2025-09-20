package api

import (
	"Final/pkg/db"
	"net/http"
	"strings"
	"time"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func isDate(search string) bool {
	normalized := strings.ReplaceAll(search, ",", ".")
	_, err := time.Parse(DBdateFormat, normalized)
	return err == nil
}
func convertDate(dateStr string) (string, error) {
	normalized := strings.ReplaceAll(dateStr, ",", ".")
	t, err := time.Parse(DBdateFormat, normalized)
	if err != nil {
		return "", err
	}
	return t.Format(dateformat), nil
}

func TasksHandler(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("search")
	var result []*db.Task
	var err error

	if search != "" {
		if isDate(search) {
			date, err := convertDate(search)
			if err != nil {
				writeJson(w, http.StatusBadRequest, map[string]string{"error": "Invalid date format"})
				return
			}
			result, err = db.DateTask(date, limit)
			if err != nil {
				writeJson(w, http.StatusInternalServerError, map[string]string{"error": "Can't show task with date"})
				return
			}
		} else {
			result, err = db.SearchTask(search, limit)
			if err != nil {
				writeJson(w, http.StatusInternalServerError, map[string]string{"error": "Can't search tasks"}) // Изменяем текст ошибки
				return
			}
		}
	} else {
		result, err = db.Tasks(limit)
	}
	if err != nil {
		writeJson(w, http.StatusInternalServerError, map[string]string{"error": "Internal server error"})
		return
	}
	if result == nil {
		result = []*db.Task{}
	}

	writeJson(w, http.StatusOK, TasksResp{Tasks: result})
}
