package db

import (
	"database/sql"
	"fmt"
	"os"

	_ "modernc.org/sqlite"
)

var db *sql.DB

const schema string = `
CREATE TABLE IF NOT EXISTS scheduler (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	date CHAR(8) NOT NULL DEFAULT "",
	title VARCHAR(256) NOT NULL DEFAULT "",
	comment TEXT,
	repeat VARCHAR(128)
);

CREATE INDEX date_index ON scheduler (date); 
`

func Init(dbFile string) error {
	_, err := os.Stat(dbFile)

	var install bool

	if err != nil {
		install = true
	}

	db, err = sql.Open("sqlite", dbFile)
	if err != nil {
		fmt.Println("не удалось открыть базу данных", err)
	}

	if install {
		_, err = db.Exec(schema)
		if err != nil {
			fmt.Println("ошибка проектирования базы данных")
		}
		fmt.Println("база данных успешно создана")
	}

	return nil

}

// функция закрытия бд
func Close() error {
	if db != nil {
		return db.Close()
	}

	return nil
}
