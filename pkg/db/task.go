package db

import (
	"database/sql"
	"fmt"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

// AddTask adds task into data base
func AddTask(task *Task) (int, error) {
	var id int64
	query := `
	INSERT INTO scheduler (date, title, comment, repeat) 
	VALUES (:date, :title, :comment, :repeat)
	`

	result, err := db.Exec(query,
		sql.Named("date", task.Date),
		sql.Named("title", task.Title),
		sql.Named("comment", task.Comment),
		sql.Named("repeat", task.Repeat),
	)
	if err != nil {
		return 0, fmt.Errorf("can't add task: %v", err)
	}
	id, err = result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("can't recive id for added task: %v", err)
	}
	return int(id), nil
}

// Tasks returns all tasks from data base
func Tasks(limit int) ([]*Task, error) {

	query := `
	SELECT id, date, title, comment, repeat 
	FROM scheduler 
	ORDER BY date ASC 
	LIMIT :limit
	`
	if limit <= 0 || limit > 50 {
		limit = 50
	}
	rows, err := db.Query(query, sql.Named("limit", limit))
	if err != nil {
		return nil, fmt.Errorf("can't get tasks: %v", err)
	}
	defer rows.Close()

	result := make([]*Task, 0)

	for rows.Next() {
		var task Task
		err := rows.Scan(
			&task.ID,
			&task.Date,
			&task.Title,
			&task.Comment,
			&task.Repeat,
		)
		if err != nil {
			return nil, fmt.Errorf("can't scan task: %v", err)
		}
		result = append(result, &task)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("rows error: %v", err)
	}

	return result, nil
}

// SearchTask are searchin in data base within search patern in Title or Comment
func SearchTask(search string, limit int) ([]*Task, error) {

	query := `SELECT id, date, title, comment, repeat 
	FROM scheduler 
	WHERE title LIKE :search OR comment LIKE :search 
	ORDER BY date ASC
	LIMIT :limit`

	searchString := "%" + search + "%"

	rows, err := db.Query(query,
		sql.Named("search", searchString),
		sql.Named("limit", limit),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]*Task, 0)

	for rows.Next() {
		var task Task
		err := rows.Scan(
			&task.ID,
			&task.Date,
			&task.Title,
			&task.Comment,
			&task.Repeat,
		)
		if err != nil {
			return nil, err
		}
		result = append(result, &task)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

// DateTask shows task with specified date
func DateTask(date string, limit int) ([]*Task, error) {

	query := `
    SELECT id, date, title, comment, repeat 
    FROM scheduler 
    WHERE date = :date 
    ORDER BY date ASC 
    LIMIT :limit
    `
	rows, err := db.Query(query,
		sql.Named("date", date),
		sql.Named("limit", limit),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]*Task, 0)

	for rows.Next() {
		var task Task
		err := rows.Scan(
			&task.ID,
			&task.Date,
			&task.Title,
			&task.Comment,
			&task.Repeat,
		)
		if err != nil {
			return nil, err
		}
		result = append(result, &task)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

// GetTask shows task with the specified id
func GetTask(id string) (*Task, error) {

	query := `
    SELECT id, date, title, comment, repeat 
    FROM scheduler 
    WHERE id = :id 
    `
	var task Task
	err := db.QueryRow(query, sql.Named("id", id)).Scan(
		&task.ID,
		&task.Date,
		&task.Title,
		&task.Comment,
		&task.Repeat,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("task hasn't found")
		}
		return nil, fmt.Errorf("can't get task: %v", err)
	}

	return &task, nil
}

// UpdateTask are updates task in Data Base
func UpdateTask(task *Task) error {

	query := `
    UPDATE scheduler 
    SET date = :date, title = :title, comment = :comment, repeat = :repeat
    WHERE id = :id
    `

	result, err := db.Exec(query,
		sql.Named("date", task.Date),
		sql.Named("title", task.Title),
		sql.Named("comment", task.Comment),
		sql.Named("repeat", task.Repeat),
		sql.Named("id", task.ID),
	)
	if err != nil {
		return fmt.Errorf("can't update task: %v", err)
	}

	count, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("no rows have changed in Data Base: %v", err)
	}

	if count == 0 {
		return fmt.Errorf("task hasn't updated")
	}

	return nil
}

// DeleteTask deletes task with specified id
func DeleteTask(id string) error {

	query := `
	DELETE FROM scheduler 
	WHERE id = :id
	`

	result, err := db.Exec(query, sql.Named("id", id))
	if err != nil {
		return fmt.Errorf("can't delete task: %v", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("can't get rows affected: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("no task was deleted")
	}
	return nil
}

// UpdateTaskDate updates only date
func UpdateTaskDate(id string, newDate string) error {

	query := `
	UPDATE scheduler 
	SET date = :date 
	WHERE id = :id
	`

	result, err := db.Exec(query,
		sql.Named("date", newDate),
		sql.Named("id", id),
	)
	if err != nil {
		return fmt.Errorf("can't update task date: %v", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("can't get rows affected: %v", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("no task was updated with date")
	}
	return nil
}
