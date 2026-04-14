package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const TimeFormat string = "20060102"

// функция, которая проверяет, что date больше now
func afterNow(date, now time.Time) bool {
	return date.After(now)
}

// функция повтора задач
func NextDate(now time.Time, dstart string, repeat string) (string, error) {

	//проверка на пустую строку
	if repeat == "" {
		return "", errors.New("в параметре repeat передана пустая строка")
	}

	//получили слайс из repeat
	slice := strings.Split(repeat, " ")

	//проверка на допустимые символы
	if slice[0] != "y" && slice[0] != "d" {
		return "", errors.New("недопустимые символы")
	}

	//преобразовали dstart в тип time.Time
	date, err := time.Parse(TimeFormat, dstart)
	if err != nil {
		return "", errors.New("не удалось преобразовать строку в время")
	}

	//если в правиле повторения стоит буква d - следовательно прибавляем дни
	if slice[0] == "d" {

		if len(slice) < 2 {
			return "", errors.New("для d отсутсвтует второй элемент")
		}

		//преобразовали число из строкового типа в интовый
		interval, err := strconv.Atoi(slice[1])
		if err != nil {
			return "", errors.New("не удалось преобразовать строку в число")
		}
		//проверка на допустимый интервал
		if interval <= 0 || interval > 400 {
			return "", errors.New("недопустимый интервал")
		}

		currentDate := date

		for {
			nextDate := currentDate.AddDate(0, 0, interval)
			if afterNow(nextDate, now) {
				return nextDate.Format(TimeFormat), nil
			}
			currentDate = nextDate
		}

	}

	//если в правиле повторения стоит буква y - следовательно прибавляем год
	if slice[0] == "y" {
		currentDate := date
		for {
			nextDate := currentDate.AddDate(1, 0, 0)
			if afterNow(nextDate, now) {
				return nextDate.Format(TimeFormat), nil
			}
			currentDate = nextDate
		}

	}

	return "", errors.New("не удалось произвести повторение")
}

func nextDayHandler(w http.ResponseWriter, r *http.Request) {
	//проверка метода
	if r.Method != http.MethodGet {
		jsonErrorResponse(w, "неправильный метод", http.StatusBadRequest)
		return
	}
	//получили значение параметра now
	now := r.FormValue("now")

	//вспомогательная переменная, на случай если параметр now не передан
	var timeNow time.Time

	var err error

	if now == "" {
		timeNow = time.Now()
	} else {
		timeNow, err = time.Parse(TimeFormat, now)
		if err != nil {
			http.Error(w, "не удалось конвертировать строку в время", http.StatusBadRequest)
			return
		}
	}

	//получиили значение параметра date
	date := r.FormValue("date")
	if date == "" {
		http.Error(w, "не передан параметр date", http.StatusBadRequest)
		return
	}
	//получили значение параметра repeat
	repeat := r.FormValue("repeat")
	if repeat == "" {
		http.Error(w, "не передан параметр repeat", http.StatusBadRequest)
		return
	}

	finalDate, err := NextDate(timeNow, date, repeat)
	if err != nil {
		http.Error(w, "не удалось получить финальную дату повтора", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(finalDate))
}
