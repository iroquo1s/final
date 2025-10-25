package server

import (
	"fmt"
	"log"
	"net/http"
	"path/filepath"
)

// Start запускает веб-сервер на указанном порту
func Start(port int) error {
	// Настраиваем обработчики
	setupRoutes()

	// Запускаем сервер
	addr := fmt.Sprintf(":%d", port)
	log.Printf("Сервер запущен на http://localhost%s", addr)
	log.Printf("Главная страница: http://localhost%s/", addr)

	return http.ListenAndServe(addr, nil)
}

func setupRoutes() {
	// Получаем абсолютный путь к директории web
	webDir, err := filepath.Abs("../web")
	if err != nil {
		webDir = "./web" // fallback на относительный путь
	}

	// Создаем файловый сервер для статических файлов
	fs := http.FileServer(http.Dir(webDir))

	// Все запросы к корню и статическим файлам направляем к файловому серверу
	http.Handle("/", fs)
}
