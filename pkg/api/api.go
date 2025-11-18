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
		if r.URL.Query().Get("id") == "" {
			jsonErrorResponse(w, "не указан id", http.StatusBadRequest)
			return
		} else {
			tasksIdHandler(w, r)
		}
	case http.MethodPut:
		updateHandler(w, r)
	case http.MethodDelete:
		deleteHandler(w, r)
	}

}
