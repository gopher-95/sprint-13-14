package api

import (
	"net/http"
)

func Init() {
	http.HandleFunc("/api/nextdate", nextDayHandler)

	//получение задачи
	http.HandleFunc("/api/tasks", tasksHandler)

	http.HandleFunc("/api/task", taskHandler)

	//POST запрос о выполнении задачи
	http.HandleFunc("/api/task/done", doneHandler)
}

func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		addTaskHandler(w, r)
	case http.MethodGet:
		tasksIdHandler(w, r)
	case http.MethodPut:
		updateHandler(w, r)
	case http.MethodDelete:
		deleteHandler(w, r)
	default:
		jsonErrorResponse(w, "метод недоступен", http.StatusMethodNotAllowed)
	}
}
