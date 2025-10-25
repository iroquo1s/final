package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"

	"my_todo_project/pkg/api"
	"my_todo_project/pkg/db"
)

func main() {
	// Инициализируем базу данных
	dbFile := getDBFile()
	err := db.Init(dbFile)
	if err != nil {
		log.Fatal("Ошибка инициализации БД:", err)
	}
	defer db.Close()

	// Инициализируем API обработчики
	api.Init()

	// Узнаем какой порт использовать
	port := getPort()

	// Настраиваем обработку файлов
	setupFileServer()

	// Запускаем сервер
	fmt.Printf("Запускаю сервер на порту %d...\n", port)
	fmt.Printf("База данных: %s\n", dbFile)
	fmt.Printf("Откройте в браузере: http://localhost:%d\n", port)

	err = http.ListenAndServe(":"+strconv.Itoa(port), nil)
	if err != nil {
		log.Fatal("Ошибка запуска сервера:", err)
	}
}

func getPort() int {
	// Сначала проверяем переменную окружения
	envPort := os.Getenv("TODO_PORT")
	if envPort != "" {
		// Пробуем преобразовать строку в число
		port, err := strconv.Atoi(envPort)
		if err == nil {
			fmt.Printf("Использую порт из переменной TODO_PORT: %d\n", port)
			return port
		}
		fmt.Printf("Ошибка чтения порта из TODO_PORT: %s, использую порт по умолчанию\n", envPort)
	}

	// Если переменной нет или она некорректна, используем порт по умолчанию
	fmt.Println("Использую порт по умолчанию: 7540")
	return 7540
}

func getDBFile() string {
	// Проверяем переменную окружения для пути к БД
	dbFile := os.Getenv("TODO_DBFILE")
	if dbFile != "" {
		fmt.Printf("Использую базу данных из TODO_DBFILE: %s\n", dbFile)
		return dbFile
	}

	// Используем файл по умолчанию
	fmt.Println("Использую базу данных по умолчанию: scheduler.db")
	return "scheduler.db"
}

func setupFileServer() {
	// Проверяем существует ли папка web
	if _, err := os.Stat("web"); os.IsNotExist(err) {
		fmt.Println("ВНИМАНИЕ: Папка 'web' не найдена!")
		fmt.Println("Убедитесь что в той же папке где программа есть папка 'web' с файлами")
	} else {
		fmt.Println("Папка 'web' найдена, настраиваю файловый сервер...")
	}

	// Настраиваем раздачу файлов из папки web
	fileServer := http.FileServer(http.Dir("web"))
	http.Handle("/", fileServer)

	fmt.Println("Файловый сервер настроен!")
}
