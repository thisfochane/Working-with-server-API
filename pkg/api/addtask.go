package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"go_final_project/pkg/constants"
	"go_final_project/pkg/db"
	"io"
	"log"
	"net/http"
	"time"
)

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	if err := enc.Encode(data); err != nil {
		log.Printf("encode JSON response error: %v", err)
	}
}

func AfterNow(date, now time.Time) bool {
	date = time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	now = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	return date.After(now)
}

func checkDate(task *db.Task) error {
	now := time.Now()

	if task.Date == "" {
		task.Date = now.Format(constants.DateFormat)
	}

	t, err := time.Parse(constants.DateFormat, task.Date)
	if err != nil {
		return errors.New("дата представлена в неверном формате")
	}

	var next string
	if task.Repeat != "" {
		next, err = db.NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return fmt.Errorf("неверный формат правила повторения: %w", err)
		}
	}

	if !AfterNow(t, now) {
		if task.Repeat == "" {
			task.Date = now.Format(constants.DateFormat)
		} else {
			task.Date = next
		}
	}

	return nil
}

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ошибка чтения тела запроса"})
		return
	}
	err = json.Unmarshal(body, &task)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ошибка десериализации JSON"})
		return
	}

	if task.Title == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "не указан заголовок задачи"})
		return
	}

	err = checkDate(&task)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": fmt.Sprintf("ошибка добавления задачи: %v", err)})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{"id": fmt.Sprintf("%d", id)})
}
