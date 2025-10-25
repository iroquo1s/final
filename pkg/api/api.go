package api

import (
	"fmt"
	"net/http"
)

// Init регистрирует все API обработчики
func Init() {
	// Открытые эндпоинты (не требуют аутентификации)
	http.HandleFunc("/api/nextdate", nextDateHandler)
	http.HandleFunc("/api/signin", signinHandler)

	// Защищенные эндпоинты (требуют аутентификации)
	http.HandleFunc("/api/task", authMiddleware(taskHandler))
	http.HandleFunc("/api/tasks", authMiddleware(tasksHandler))
	http.HandleFunc("/api/task/done", authMiddleware(doneHandler))

	fmt.Println("✅ API обработчики зарегистрированы")
	fmt.Println("✅ Аутентификация настроена")
}
