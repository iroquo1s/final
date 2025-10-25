package api

import (
	"encoding/json"
	"net/http"
)

// writeJSON записывает JSON ответ
func writeJSON(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)

	jsonData, err := json.Marshal(data)
	if err != nil {
		// Если ошибка при маршалинге, возвращаем ошибку
		errorResponse := map[string]string{"error": "Ошибка формирования ответа"}
		jsonError, _ := json.Marshal(errorResponse)
		w.Write(jsonError)
		return
	}

	w.Write(jsonData)
}

// writeJSONError записывает JSON ответ с ошибкой
func writeJSONError(w http.ResponseWriter, message string, statusCode int) {
	response := map[string]string{"error": message}
	writeJSON(w, response, statusCode)
}

// setCORSHeaders устанавливает CORS заголовки
func setCORSHeaders(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}
