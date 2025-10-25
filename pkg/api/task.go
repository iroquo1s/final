package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"my_todo_project/pkg/db"
)

// taskHandler обрабатывает все запросы к /api/task
func taskHandler(w http.ResponseWriter, r *http.Request) {
	setCORSHeaders(w)

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Роутинг по методам
	switch r.Method {
	case http.MethodPost:
		addTaskHandler(w, r)
	case http.MethodGet:
		getTaskHandler(w, r)
	case http.MethodPut:
		updateTaskHandler(w, r)
	case http.MethodDelete:
		deleteTaskHandler(w, r)
	default:
		writeJSONError(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
	}
}

// getTaskHandler обрабатывает GET запросы для получения задачи по ID
func getTaskHandler(w http.ResponseWriter, r *http.Request) {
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

	// Конвертируем в формат API (id как строка)
	taskResp := TaskResp{
		ID:      strconv.Itoa(task.ID),
		Date:    task.Date,
		Title:   task.Title,
		Comment: task.Comment,
		Repeat:  task.Repeat,
	}

	// Возвращаем успешный ответ
	writeJSON(w, taskResp, http.StatusOK)
}

// updateTaskHandler обрабатывает PUT запросы для обновления задачи
func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	// Парсим JSON из тела запроса
	var taskReq struct {
		ID      string `json:"id"`
		Date    string `json:"date"`
		Title   string `json:"title"`
		Comment string `json:"comment"`
		Repeat  string `json:"repeat"`
	}

	err := json.NewDecoder(r.Body).Decode(&taskReq)
	if err != nil {
		writeJSONError(w, fmt.Sprintf("Ошибка разбора JSON: %v", err), http.StatusBadRequest)
		return
	}

	// Проверяем обязательные поля
	if taskReq.ID == "" {
		writeJSONError(w, "Не указан идентификатор задачи", http.StatusBadRequest)
		return
	}

	if taskReq.Title == "" {
		writeJSONError(w, "Не указан заголовок задачи", http.StatusBadRequest)
		return
	}

	// Преобразуем ID в число
	taskID, err := strconv.Atoi(taskReq.ID)
	if err != nil {
		writeJSONError(w, "Неверный идентификатор задачи", http.StatusBadRequest)
		return
	}

	// Создаем структуру задачи для БД
	task := &db.Task{
		ID:      taskID,
		Date:    taskReq.Date,
		Title:   taskReq.Title,
		Comment: taskReq.Comment,
		Repeat:  taskReq.Repeat,
	}

	// Валидируем и обрабатываем задачу
	err = validateTaskForUpdate(task)
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Обновляем задачу в БД
	err = db.UpdateTask(task)
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusNotFound)
		return
	}

	// Возвращаем успешный ответ
	writeJSON(w, map[string]interface{}{}, http.StatusOK)
}

// validateTaskForUpdate валидирует задачу для обновления
func validateTaskForUpdate(task *db.Task) error {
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

// deleteTaskHandler обрабатывает DELETE запросы для удаления задачи
func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	// Получаем параметр ID
	id := r.FormValue("id")
	if id == "" {
		writeJSONError(w, "Не указан идентификатор задачи", http.StatusBadRequest)
		return
	}

	// Удаляем задачу из БД
	err := db.DeleteTask(id)
	if err != nil {
		writeJSONError(w, err.Error(), http.StatusNotFound)
		return
	}

	// Возвращаем успешный ответ
	writeJSON(w, map[string]interface{}{}, http.StatusOK)
}
