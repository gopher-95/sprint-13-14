package api

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/gopher-95/sprint-13-14/pkg/db"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

// GET запрос, который возвращает все задачи
func tasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := db.Tasks(50)
	if err != nil {
		jsonErrorResponse(w, "не удалось получить данные", http.StatusBadRequest)
		return
	}

	if tasks == nil {
		tasks = []*db.Task{}
	}

	writeJson(w, TasksResp{
		Tasks: tasks,
	})
}

// GET запрос, который получает задачу по заданному id
func tasksIdHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	if r.URL.Query().Get("id") == "" {
		jsonErrorResponse(w, "не указан id", http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		jsonErrorResponse(w, "задача не найдена", http.StatusBadRequest)
		return
	}
	writeJson(w, task)
}

// PUT запрос, который обновляет задачу
func updateHandler(w http.ResponseWriter, r *http.Request) {
	//в эту переменную положим структуру, которая пришла от клиента
	var task db.Task

	//получаем тело запроса
	body, err := io.ReadAll(r.Body)
	if err != nil {
		jsonErrorResponse(w, "не удалось прочитать тело запроса", http.StatusBadRequest)
		return
	}

	defer r.Body.Close()

	//десериализация данных из JSON в структуру
	err = json.Unmarshal(body, &task)
	if err != nil {
		jsonErrorResponse(w, "Ошибка десериализации json", http.StatusBadRequest)
		return
	}
	//обновляем данные с помощью функции UpdateTask
	err = db.UpdateTask(&task)
	if err != nil {
		jsonErrorResponse(w, "не удалось редактировать данные", http.StatusBadRequest)
		return
	}

	//проверка на непустое поле title
	if task.Title == "" {
		jsonErrorResponse(w, "Не указан заголовок задачи", http.StatusBadRequest)
		return
	}

	//проверка на корректно полученную дату
	if checkDate(&task) != nil {
		jsonErrorResponse(w, "не указан id", http.StatusBadRequest)
		return
	}

	writeJson(w, struct{}{})
}

func doneHandler(w http.ResponseWriter, r *http.Request) {
	//получаем id задачи по ее URL параметру
	id := r.URL.Query().Get("id")

	//получаем структуру task по уже найденному параметру id
	task, err := db.GetTask(id)
	if err != nil {
		jsonErrorResponse(w, "не удалось получить задачу", http.StatusBadRequest)
		return
	}

	//если правило повторения не указано - удаляем задачу
	if task.Repeat == "" {
		err = db.DeleteTask(id)
		if err != nil {
			jsonErrorResponse(w, "не удалось удалить задачу", http.StatusBadRequest)
		}
		writeJson(w, struct{}{})
	}

	//если правило повторения указано - ищем следующую дату и обновляем значение
	if task.Repeat != "" {
		now := time.Now()
		next, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			jsonErrorResponse(w, "не удалось получить следующую дату", http.StatusBadGateway)
			return
		}
		err = db.UpdateDate(next, id)
		if err != nil {
			jsonErrorResponse(w, "не удалось обновить следующую дату", http.StatusBadGateway)
			return
		}

		writeJson(w, struct{}{})
	}

}

func deleteHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	if id == "" {
		jsonErrorResponse(w, "не указан id", http.StatusBadRequest)
		return
	}

	err := db.DeleteTask(id)
	if err != nil {
		jsonErrorResponse(w, "не удалось удалить задачу", http.StatusBadGateway)
		return
	}

	writeJson(w, struct{}{})

}
