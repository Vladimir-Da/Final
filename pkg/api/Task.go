package api

import (
	"Final/pkg/db"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type taskResponse struct {
	ID    int    `json:"id,omitempty"`
	Error string `json:"error,omitempty"`
}

func checkDate(task *db.Task) error {
	if task.Title == "" {
		return fmt.Errorf("title is required")
	}
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	if task.Date == "" {
		task.Date = today.Format(dateformat)
		return nil
	}

	t, err := time.Parse(dateformat, task.Date)
	if err != nil {
		return fmt.Errorf("invalid date format")
	}

	taskDate := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, now.Location())

	// special case "d 1"
	if strings.HasPrefix(task.Repeat, "d ") {
		parts := strings.Split(task.Repeat, " ")
		if len(parts) == 2 && parts[1] == "1" {
			if !taskDate.Equal(today) {
				task.Date = today.Format(dateformat)
			}
			return nil
		}
	}
	if taskDate.Year() < 2000 {
		if task.Repeat == "y" {
			task.Date = today.Format(dateformat)
		} else {
			next, err := NextDate(now, today.Format(dateformat), task.Repeat)
			if err != nil {
				return fmt.Errorf("can't calculate next date: %w", err)
			}
			task.Date = next
		}
		return nil
	}

	if task.Repeat != "" {
		if err := repeatCheck(task.Repeat); err != nil {
			return fmt.Errorf("invalid repeat rule: %w", err)
		}

		next, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return fmt.Errorf("can't calculate next date: %w", err)
		}

		if taskDate.Before(today) {
			task.Date = next
		}
	} else {
		if taskDate.Before(today) {
			task.Date = today.Format(dateformat)
		}
	}

	return nil
}

// repeatCheck check if repeat string is supported
func repeatCheck(repeat string) error {
	if repeat == "" {
		return nil
	}

	if repeat == "y" {
		return nil
	}

	if strings.HasPrefix(repeat, "d ") {
		parts := strings.Split(repeat, " ")
		if len(parts) != 2 {
			return fmt.Errorf("invalid day format")
		}
		days, err := strconv.Atoi(parts[1])
		if err != nil || days <= 0 || days > 400 {
			return fmt.Errorf("days must be between 1 and 400")
		}
		return nil
	}
	if strings.HasPrefix(repeat, "m ") {
		return fmt.Errorf(" month isnt supported")
	}
	if strings.HasPrefix(repeat, "w ") {
		parts := strings.Split(repeat, " ")
		if len(parts) != 2 {
			return fmt.Errorf("invalid week format")
		}
		days := strings.Split(parts[1], ",")
		if len(days) == 0 {
			return fmt.Errorf("no days specified")
		}
		for _, dayStr := range days {
			day, err := strconv.Atoi(dayStr)
			if err != nil || day < 1 || day > 7 {
				return fmt.Errorf("weekday must be between 1 and 7")
			}
		}
		return nil
	}

	return fmt.Errorf("unknown repeat format: %s", repeat)
}

// AddTaskHandler adds task
func AddTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeJson(w, http.StatusBadRequest, taskResponse{Error: "Can't read your data"})
		return
	}
	defer r.Body.Close()
	if err := json.Unmarshal(body, &task); err != nil {
		writeJson(w, http.StatusBadRequest, taskResponse{Error: "Can't unmarshal your data"})
		return
	}
	if task.Title == "" {
		writeJson(w, http.StatusBadRequest, taskResponse{Error: "Empty title"})
		return
	}
	if err := checkDate(&task); err != nil {
		writeJson(w, http.StatusBadRequest, taskResponse{Error: err.Error()})
		return
	}
	id, err := db.AddTask(&task)
	if err != nil {
		writeJson(w, http.StatusInternalServerError, taskResponse{Error: "Can't add task to Data Base"})
		return
	}
	writeJson(w, http.StatusCreated, taskResponse{ID: int(id)})
}

// UpdateTaskHandler updates task
func UpdateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeJson(w, http.StatusBadRequest, taskResponse{Error: "Can't read your data"})
		return
	}
	defer r.Body.Close()
	if err := json.Unmarshal(body, &task); err != nil {
		writeJson(w, http.StatusBadRequest, taskResponse{Error: "Can't unmarshal your data"})
		return
	}
	if task.Title == "" {
		writeJson(w, http.StatusBadRequest, taskResponse{Error: "Empty title"})
		return
	}
	if err := checkDate(&task); err != nil {
		writeJson(w, http.StatusInternalServerError, taskResponse{Error: err.Error()})
		return
	}
	err = db.UpdateTask(&task)
	if err != nil {
		writeJson(w, http.StatusInternalServerError, taskResponse{Error: err.Error()})
		return
	}
	writeJson(w, http.StatusCreated, map[string]any{})
}

// returns task with id
func GetTaskHandler(w http.ResponseWriter, r *http.Request) {
	idGet := r.URL.Query().Get("id")
	if idGet == "" {
		writeJson(w, http.StatusBadRequest, taskResponse{Error: "epmty id task"})
		return
	}
	task, err := db.GetTask(idGet)
	if err != nil {
		writeJson(w, http.StatusNotFound, taskResponse{Error: err.Error()})
		return
	}
	writeJson(w, http.StatusOK, task)
}

// DoneTaskHandler if no repeat task then can be deleted
func DoneTaskHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		writeJson(w, http.StatusBadRequest, taskResponse{Error: "epmty id task"})
		return
	}
	task, err := db.GetTask(idStr)
	if err != nil {
		writeJson(w, http.StatusInternalServerError, taskResponse{Error: err.Error()})
		return
	}
	// can delete task
	if task.Repeat == "" {
		err = db.DeleteTask(idStr)
		if err != nil {
			writeJson(w, http.StatusInternalServerError, taskResponse{Error: err.Error()})
			return
		}
	} else {
		// repetable task
		now := time.Now()
		nextDate, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			writeJson(w, http.StatusInternalServerError, taskResponse{Error: err.Error()})
			return
		}
		// update date
		err = db.UpdateTaskDate(idStr, nextDate)
		if err != nil {
			writeJson(w, http.StatusInternalServerError, taskResponse{Error: err.Error()})
			return
		}
	}

	writeJson(w, http.StatusOK, map[string]any{})
}

// DeleteTaskHandler delete task  with id
func DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		writeJson(w, http.StatusBadRequest, taskResponse{Error: "epmty id task"})
		return
	}

	err := db.DeleteTask(idStr)
	if err != nil {
		writeJson(w, http.StatusInternalServerError, taskResponse{Error: err.Error()})
		return
	}

	writeJson(w, http.StatusOK, map[string]any{})
}
