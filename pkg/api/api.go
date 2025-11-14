package api

import "net/http"

func Init() {
	http.HandleFunc("/api/nextdate", nextDayHandler)

	http.HandleFunc("/api/task", taskHandler)

}

func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		addTaskHandler(w, r)
	case http.MethodGet:
		tasksHandler(w, r)
	}

}
