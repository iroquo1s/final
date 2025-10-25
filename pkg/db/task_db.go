package db

import (
	"database/sql"
	"fmt"
	"strconv"
	"time"
)

// AddTask добавляет новую задачу в базу данных
func AddTask(task *Task) (int64, error) {
	if DB == nil {
		return 0, fmt.Errorf("база данных не инициализирована")
	}

	// SQL запрос для вставки задачи
	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`

	// Выполняем запрос
	result, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, fmt.Errorf("ошибка при добавлении задачи: %v", err)
	}

	// Получаем ID добавленной записи
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("ошибка при получении ID: %v", err)
	}

	return id, nil
}

// Tasks возвращает список задач с ограничением по количеству
func Tasks(limit int) ([]*Task, error) {
	if DB == nil {
		return nil, fmt.Errorf("база данных не инициализирована")
	}

	// SQL запрос для получения задач
	query := `SELECT id, date, title, comment, repeat 
	          FROM scheduler 
	          ORDER BY date ASC 
	          LIMIT ?`

	// Выполняем запрос
	rows, err := DB.Query(query, limit)
	if err != nil {
		return nil, fmt.Errorf("ошибка при получении задач: %v", err)
	}
	defer rows.Close()

	// Сканируем результаты
	var tasks []*Task
	for rows.Next() {
		var task Task
		err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, fmt.Errorf("ошибка сканирования задачи: %v", err)
		}
		tasks = append(tasks, &task)
	}

	// Проверяем ошибки итерации
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка при обработке результатов: %v", err)
	}

	// ВАЖНО: Всегда возвращаем не-nil слайс
	if tasks == nil {
		tasks = []*Task{}
	}

	return tasks, nil
}

// SearchTasks возвращает задачи по поисковому запросу (задание со звездочкой)
func SearchTasks(search string, limit int) ([]*Task, error) {
	if DB == nil {
		return nil, fmt.Errorf("база данных не инициализирована")
	}

	// Проверяем, является ли поисковый запрос датой в формате 02.01.2006
	if isDateSearch(search) {
		// Преобразуем дату из формата 02.01.2006 в 20060102
		date, err := convertDateToDBFormat(search)
		if err == nil {
			// Ищем по дате
			query := `SELECT id, date, title, comment, repeat 
			          FROM scheduler 
			          WHERE date = ? 
			          ORDER BY date ASC 
			          LIMIT ?`

			rows, err := DB.Query(query, date, limit)
			if err != nil {
				return nil, fmt.Errorf("ошибка при поиске по дате: %v", err)
			}
			defer rows.Close()

			tasks, err := scanTasks(rows)
			if err != nil {
				return nil, err
			}
			return tasks, nil
		}
		// Если не удалось преобразовать дату, продолжаем с обычным поиском
	}

	// Обычный поиск по заголовку и комментарию
	searchPattern := "%" + search + "%"
	query := `SELECT id, date, title, comment, repeat 
	          FROM scheduler 
	          WHERE title LIKE ? OR comment LIKE ? 
	          ORDER BY date ASC 
	          LIMIT ?`

	rows, err := DB.Query(query, searchPattern, searchPattern, limit)
	if err != nil {
		return nil, fmt.Errorf("ошибка при поиске задач: %v", err)
	}
	defer rows.Close()

	tasks, err := scanTasks(rows)
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

// scanTasks сканирует строки результатов в слайс задач
func scanTasks(rows *sql.Rows) ([]*Task, error) {
	var tasks []*Task
	for rows.Next() {
		var task Task
		err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return nil, fmt.Errorf("ошибка сканирования задачи: %v", err)
		}
		tasks = append(tasks, &task)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("ошибка при обработке результатов: %v", err)
	}

	// Всегда возвращаем не-nil слайс
	if tasks == nil {
		tasks = []*Task{}
	}

	return tasks, nil
}

// isDateSearch проверяет, является ли строка датой в формате 02.01.2006
func isDateSearch(s string) bool {
	if len(s) != 10 {
		return false
	}
	if s[2] != '.' || s[5] != '.' {
		return false
	}
	return true
}

// convertDateToDBFormat преобразует дату из 02.01.2006 в 20060102
func convertDateToDBFormat(dateStr string) (string, error) {
	// Парсим дату в формате 02.01.2006
	date, err := time.Parse("02.01.2006", dateStr)
	if err != nil {
		return "", err
	}
	// Преобразуем в формат 20060102
	return date.Format("20060102"), nil
}

// GetTask возвращает задачу по ID
func GetTask(id string) (*Task, error) {
	if DB == nil {
		return nil, fmt.Errorf("база данных не инициализирована")
	}

	// Преобразуем ID в число
	taskID, err := strconv.Atoi(id)
	if err != nil {
		return nil, fmt.Errorf("неверный идентификатор задачи")
	}

	// SQL запрос для получения задачи
	query := `SELECT id, date, title, comment, repeat 
	          FROM scheduler 
	          WHERE id = ?`

	var task Task
	err = DB.QueryRow(query, taskID).Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("задача не найдена")
		}
		return nil, fmt.Errorf("ошибка при получении задачи: %v", err)
	}

	return &task, nil
}

// UpdateTask обновляет задачу
func UpdateTask(task *Task) error {
	if DB == nil {
		return fmt.Errorf("база данных не инициализирована")
	}

	// SQL запрос для обновления задачи
	query := `UPDATE scheduler 
	          SET date = ?, title = ?, comment = ?, repeat = ? 
	          WHERE id = ?`

	// Выполняем запрос
	result, err := DB.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, task.ID)
	if err != nil {
		return fmt.Errorf("ошибка при обновлении задачи: %v", err)
	}

	// Проверяем, что задача была обновлена
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка при проверке обновления: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("задача не найдена")
	}

	return nil
}

// DeleteTask удаляет задачу по ID
func DeleteTask(id string) error {
	if DB == nil {
		return fmt.Errorf("база данных не инициализирована")
	}

	// Преобразуем ID в число
	taskID, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("неверный идентификатор задачи")
	}

	// SQL запрос для удаления задачи
	query := `DELETE FROM scheduler WHERE id = ?`

	// Выполняем запрос
	result, err := DB.Exec(query, taskID)
	if err != nil {
		return fmt.Errorf("ошибка при удалении задачи: %v", err)
	}

	// Проверяем, что задача была удалена
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка при проверке удаления: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("задача не найдена")
	}

	return nil
}

// UpdateDate обновляет только дату задачи
func UpdateDate(id string, newDate string) error {
	if DB == nil {
		return fmt.Errorf("база данных не инициализирована")
	}

	// Преобразуем ID в число
	taskID, err := strconv.Atoi(id)
	if err != nil {
		return fmt.Errorf("неверный идентификатор задачи")
	}

	// SQL запрос для обновления даты
	query := `UPDATE scheduler SET date = ? WHERE id = ?`

	// Выполняем запрос
	result, err := DB.Exec(query, newDate, taskID)
	if err != nil {
		return fmt.Errorf("ошибка при обновлении даты задачи: %v", err)
	}

	// Проверяем, что задача была обновлена
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("ошибка при проверке обновления: %v", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("задача не найдена")
	}

	return nil
}
