package api

import (
	"fmt"
	"net/http"
	"time"

	"my_todo_project/pkg/db"
)

// doneHandler обрабатывает POST запросы для отметки задачи как выполненной
func doneHandler(w http.ResponseWriter, r *http.Request) {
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

	// Получаем параметр ID
	id := r.FormValue("id")
	if id == "" {
		writeJSONError(w, "Не указан идентификатор задачи", http.StatusBadRequest)
		return
	}

	// Получаем задачу из БД
	task, err := db.GetTask(id)
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusNotFound)
		return
	}

	// Обрабатываем выполнение задачи
	if task.Repeat == "" {
		// Одноразовая задача - удаляем
		err = db.DeleteTask(id)
		if err != nil {
			writeJSONError(w, err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		// Периодическая задача - вычисляем следующую дату
		now := time.Now()
		nextDate, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			writeJSONError(w, fmt.Sprintf("Ошибка вычисления следующей даты: %v", err), http.StatusBadRequest)
			return
		}

		// Обновляем дату задачи
		err = db.UpdateDate(id, nextDate)
		if err != nil {
			writeJSONError(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

	// Возвращаем успешный ответ
	writeJSON(w, map[string]interface{}{}, http.StatusOK)
}
