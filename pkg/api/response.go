package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// сериализация данных из обычного формата в Json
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

// функция генерации ошибки в JSON формате
func jsonErrorResponse(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(statusCode)
	_, err := fmt.Fprintf(w, `{"error":"%s"}`, message)
	if err != nil {
		log.Println("ошибка работы функции jsonErrorResponse")
	}
}
