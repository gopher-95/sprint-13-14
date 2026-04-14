package main

import (
	"log"
	"net/http"
	"strconv"

	"github.com/gopher-95/sprint-13-14/pkg/api"
	"github.com/gopher-95/sprint-13-14/pkg/db"
	"github.com/gopher-95/sprint-13-14/tests"
	_ "modernc.org/sqlite"
)

func main() {
	//запуск бд
	db.Init("scheduler.db")

	defer db.Close()

	//регистрация фронтенда
	webDir := "./web"
	http.Handle("/", http.FileServer(http.Dir(webDir)))

	//регистрация остальных хэндлеров
	api.Init()

	//запуск сервера
	port := strconv.Itoa(tests.Port)
	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Println("ошибка запуска сервера", err)
	}
}
