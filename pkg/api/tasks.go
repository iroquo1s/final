package api

import (
	"fmt"
	"net/http"
	"strconv"

	"my_todo_project/pkg/db"
)

// TaskResp представляет задачу в ответе API (id как строка)
type TaskResp struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

// TasksResp представляет ответ со списком задач
type TasksResp struct {
	Tasks []*TaskResp `json:"tasks"`
}

// tasksHandler обрабатывает GET запросы для получения списка задач
func tasksHandler(w http.ResponseWriter, r *http.Request) {
	// Разрешаем CORS
	setCORSHeaders(w)

	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Проверяем метод
	if r.Method != http.MethodGet {
		writeJSONError(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	// Получаем параметр поиска
	search := r.FormValue("search")

	var tasks []*db.Task
	var err error

	if search != "" {
		// Поиск задач (задание со звездочкой)
		tasks, err = db.SearchTasks(search, 50)
	} else {
		// Получение всех задач
		tasks, err = db.Tasks(50)
	}

	if err != nil {
		writeJSONError(w, fmt.Sprintf("Ошибка получения задач: %v", err), http.StatusInternalServerError)
		return
	}

	// Конвертируем задачи в формат для ответа API
	taskResps := convertTasksToAPIFormat(tasks)

	// Возвращаем успешный ответ
	response := TasksResp{
		Tasks: taskResps,
	}
	writeJSON(w, response, http.StatusOK)
}

// convertTasksToAPIFormat конвертирует задачи из формата БД в формат API
func convertTasksToAPIFormat(tasks []*db.Task) []*TaskResp {
	var result []*TaskResp
	for _, task := range tasks {
		result = append(result, &TaskResp{
			ID:      strconv.Itoa(task.ID),
			Date:    task.Date,
			Title:   task.Title,
			Comment: task.Comment,
			Repeat:  task.Repeat,
		})
	}

	// Всегда возвращаем не-nil слайс
	if result == nil {
		result = []*TaskResp{}
	}

	return result
}
