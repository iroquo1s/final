package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

// signinHandler обрабатывает запросы на аутентификацию
func signinHandler(w http.ResponseWriter, r *http.Request) {
	// Разрешаем CORS
	setCORSHeaders(w)

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Проверяем метод
	if r.Method != http.MethodPost {
		writeJSONError(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	// Парсим JSON из тела запроса
	var request struct {
		Password string `json:"password"`
	}

	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		writeJSONError(w, fmt.Sprintf("Ошибка разбора JSON: %v", err), http.StatusBadRequest)
		return
	}

	// Получаем пароль из переменной окружения
	envPassword := os.Getenv("TODO_PASSWORD")
	if envPassword == "" {
		writeJSONError(w, "Аутентификация не настроена", http.StatusInternalServerError)
		return
	}

	// Проверяем пароль
	if request.Password != envPassword {
		writeJSONError(w, "Неверный пароль", http.StatusUnauthorized)
		return
	}

	// Генерируем токен
	token, err := generateToken(envPassword)
	if err != nil {
		writeJSONError(w, fmt.Sprintf("Ошибка генерации токена: %v", err), http.StatusInternalServerError)
		return
	}

	// Устанавливаем куку
	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    token,
		Expires:  time.Now().Add(8 * time.Hour),
		HttpOnly: true,
		Path:     "/",
	})

	// Возвращаем успешный ответ
	response := map[string]string{
		"token": token,
	}
	writeJSON(w, response, http.StatusOK)
}
