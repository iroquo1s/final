package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"my_todo_project/pkg/db"
)

// addTaskHandler обрабатывает POST запросы для добавления задач
func addTaskHandler(w http.ResponseWriter, r *http.Request) {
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
	var task db.Task
	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		writeJSONError(w, fmt.Sprintf("Ошибка разбора JSON: %v", err), http.StatusBadRequest)
		return
	}

	// Валидируем и обрабатываем задачу
	err = processTask(&task)
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Добавляем задачу в базу данных
	id, err := db.AddTask(&task)
	if err != nil {
		writeJSONError(w, fmt.Sprintf("Ошибка базы данных: %v", err), http.StatusInternalServerError)
		return
	}

	// Возвращаем успешный ответ (id как строка)
	response := map[string]interface{}{
		"id": fmt.Sprintf("%d", id), // Преобразуем число в строку
	}
	writeJSON(w, response, http.StatusOK)
}

// processTask валидирует и обрабатывает данные задачи
func processTask(task *db.Task) error {
	// Проверяем обязательное поле Title
	if task.Title == "" {
		return fmt.Errorf("не указан заголовок задачи")
	}

	// Получаем текущее время
	now := time.Now()
	today := now.Format(dateFormat)

	// Обрабатываем дату
	if task.Date == "" {
		// Если дата не указана, используем сегодня
		task.Date = today
	} else {
		// Проверяем формат даты
		date, err := time.Parse(dateFormat, task.Date)
		if err != nil {
			return fmt.Errorf("неверный формат даты: %s", task.Date)
		}

		// Нормализуем даты для сравнения (игнорируем время)
		dateNorm := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
		nowNorm := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

		// Если дата РАНЬШЕ сегодняшней (строго меньше)
		if dateNorm.Before(nowNorm) {
			if task.Repeat == "" {
				// Без повторения - используем сегодня
				task.Date = today
			} else {
				// С повторением - вычисляем следующую дату от исходной даты
				nextDate, err := NextDate(now, task.Date, task.Repeat)
				if err != nil {
					return fmt.Errorf("ошибка в правиле повторения: %v", err)
				}
				task.Date = nextDate
			}
		}
		// Если дата равна сегодняшней или в будущем - оставляем как есть
	}

	// Проверяем правило повторения (если указано)
	if task.Repeat != "" {
		// Всегда проверяем правило повторения на корректность
		_, err := NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return fmt.Errorf("неверное правило повторения: %v", err)
		}
	}

	return nil
}
