package db

import (
	"database/sql"
	"fmt"
	"os"

	_ "modernc.org/sqlite"
)

// Глобальная переменная для подключения к БД
var DB *sql.DB

// SQL для создания таблицы
const schema = `
CREATE TABLE IF NOT EXISTS scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL DEFAULT "",
    title VARCHAR(255) NOT NULL DEFAULT "",
    comment TEXT NOT NULL DEFAULT "",
    repeat VARCHAR(128) NOT NULL DEFAULT ""
);

CREATE INDEX IF NOT EXISTS idx_date ON scheduler(date);
`

// Init инициализирует базу данных
func Init(dbFile string) error {
	// Проверяем существует ли файл БД
	_, err := os.Stat(dbFile)
	install := os.IsNotExist(err)

	// Открываем базу данных
	db, err := sql.Open("sqlite", dbFile)
	if err != nil {
		return fmt.Errorf("ошибка открытия БД: %v", err)
	}

	// Проверяем подключение
	err = db.Ping()
	if err != nil {
		return fmt.Errorf("ошибка подключения к БД: %v", err)
	}

	// Если БД не существовала, создаем таблицы
	if install {
		fmt.Println("Создаю новую базу данных...")
		_, err = db.Exec(schema)
		if err != nil {
			return fmt.Errorf("ошибка создания таблиц: %v", err)
		}
		fmt.Println("✅ Таблицы созданы успешно")
	} else {
		fmt.Println("✅ База данных найдена")
	}

	// Сохраняем подключение в глобальной переменной
	DB = db

	return nil
}

// GetDB возвращает подключение к БД
func GetDB() *sql.DB {
	return DB
}

// Close закрывает подключение к БД
func Close() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}
