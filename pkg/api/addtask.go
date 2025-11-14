package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gopher-95/sprint-13-14/pkg/db"
)

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	body, err := io.ReadAll(r.Body)
	if err != nil {
		w.Header().Set("Content-Type", "application/json; charset=UTF-8")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"error":"не удалось прочитать тело запроса"}`)
		return
	}

	defer r.Body.Close()

	if err = json.Unmarshal(body, &task); err != nil {
		w.Header().Set("Content-Type", "application/json; charset=UTF-8")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"error":"Ошибка десериализации json"}`)
		return
	}

	//проверка на непустое поле title
	if task.Title == "" {
		w.Header().Set("Content-Type", "application/json; charset=UTF-8")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"error":"Не указан заголовок задачи"}`)
		return
	}

	//проверка на корректно полученную дату
	if checkDate(&task) != nil {
		w.Header().Set("Content-Type", "application/json; charset=UTF-8")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"error":"получена некорректная дата"}`)
		return
	}

	//получаем илентификатор последней добавленной записи
	id, err := db.AddTask(&task)
	if err != nil {
		w.Header().Set("Content-Type", "application/json; charset=UTF-8")
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"error":"не удалось получить идентификатор последней добавленной записи"}`)
		return
	}

	writeJson(w, map[string]int64{"id": id})

}

// фукнция сериализации данных из обычного формата в json
func writeJson(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(http.StatusOK)
	dataInBytes, err := json.Marshal(data)
	if err != nil {
		http.Error(w, "invalid", http.StatusInternalServerError)
		return
	}

	w.Write(dataInBytes)
}

// функция проверки корректности даты
func checkDate(task *db.Task) error {
	//текущее время
	now := time.Now()

	//если дата задачи не указана, вместо него подставляется текущее время
	if task.Date == "" {
		task.Date = now.Format(TimeFormat)
	}

	//если дата сегодняшняя - оставляем ее
	today := now.Format("20060102")
	if task.Date == today {
		return nil
	}

	//парсим дату задачи из строки в тип Time
	t, err := time.Parse(TimeFormat, task.Date)
	if err != nil {
		return errors.New("указана некорректная дата")
	}

	var next string

	if task.Repeat != "" {
		next, err = NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return fmt.Errorf("не удалось получить следующую дату")
		}
	}

	//если дата задачи меньше текущего времени
	if afterNow(now, t) {
		if len(task.Repeat) == 0 {
			task.Date = now.Format(TimeFormat)
		} else {
			task.Date = next
		}
	}

	return nil

}
