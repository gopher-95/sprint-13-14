package db

import (
	"database/sql"
	"errors"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func AddTask(task *Task) (int64, error) {
	//в этой переменной будем хранить последний добавленный идентификатор
	var id int64

	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (:date, :title, :comment, :repeat)`

	res, err := db.Exec(query,
		sql.Named("date", task.Date),
		sql.Named("title", task.Title),
		sql.Named("comment", task.Comment),
		sql.Named("repeat", task.Repeat))
	if err != nil {
		return 0, errors.New("произошла ошибка при добавлении данных в базу")
	}

	id, err = res.LastInsertId()
	if err != nil {
		return 0, errors.New("не удалось получить id")
	}

	return id, nil
}

func Tasks(limit int) ([]*Task, error) {
	tasks := make([]*Task, 0)

	query := `SELECT id, date, title, comment, repeat FROM scheduler LIMIT $limit`

	rows, err := db.Query(query, sql.Named("limit", limit))
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		task := &Task{}
		err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, task)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}

	return tasks, nil
}
