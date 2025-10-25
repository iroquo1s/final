package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

// NextDate вычисляет следующую дату выполнения задачи
func NextDate(now time.Time, dateStr string, repeat string) (string, error) {
	// Проверяем правило повторения
	if repeat == "" {
		return "", fmt.Errorf("правило повторения не может быть пустым")
	}

	// Парсим исходную дату
	date, err := time.Parse(dateFormat, dateStr)
	if err != nil {
		return "", fmt.Errorf("неверный формат даты: %s", dateStr)
	}

	// Разбиваем правило на части
	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", fmt.Errorf("неверный формат правила: %s", repeat)
	}

	// Обрабатываем разные типы правил
	switch parts[0] {
	case "d":
		return nextDateDaily(now, date, parts)
	case "y":
		return nextDateYearly(now, date)
	case "w":
		return nextDateWeekly(now, date, parts)
	case "m":
		return nextDateMonthly(now, date, parts)
	default:
		return "", fmt.Errorf("неподдерживаемый формат правила: %s", parts[0])
	}
}

// nextDateHandler обрабатывает запросы к /api/nextdate
func nextDateHandler(w http.ResponseWriter, r *http.Request) {
	// Разрешаем CORS для фронтенда
	setCORSHeaders(w)

	// Обрабатываем preflight запросы
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Разрешаем только GET запросы
	if r.Method != "GET" {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	// Получаем параметры из запроса
	nowStr := r.FormValue("now")
	dateStr := r.FormValue("date")
	repeat := r.FormValue("repeat")

	// Проверяем обязательные параметры
	if dateStr == "" || repeat == "" {
		http.Error(w, "Отсутствуют обязательные параметры: date или repeat", http.StatusBadRequest)
		return
	}

	// Если now не указан, используем текущую дату
	var now time.Time
	if nowStr == "" {
		now = time.Now()
	} else {
		var err error
		now, err = time.Parse(dateFormat, nowStr)
		if err != nil {
			http.Error(w, fmt.Sprintf("Неверный формат параметра now: %s", nowStr), http.StatusBadRequest)
			return
		}
	}

	// Вычисляем следующую дату
	nextDate, err := NextDate(now, dateStr, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Возвращаем результат
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(nextDate))
}

// nextDateDaily обрабатывает ежедневные повторения
func nextDateDaily(now, date time.Time, parts []string) (string, error) {
	if len(parts) < 2 {
		return "", fmt.Errorf("не указан интервал для правила 'd'")
	}

	// Парсим интервал в днях
	interval, err := strconv.Atoi(parts[1])
	if err != nil {
		return "", fmt.Errorf("неверный интервал для правила 'd': %s", parts[1])
	}

	// Проверяем допустимость интервала
	if interval <= 0 || interval > 400 {
		return "", fmt.Errorf("интервал должен быть от 1 до 400 дней")
	}

	// Вычисляем следующую дату
	result := date
	for {
		result = result.AddDate(0, 0, interval)
		if afterNow(result, now) {
			break
		}
	}

	return result.Format(dateFormat), nil
}

// nextDateYearly обрабатывает ежегодные повторения
func nextDateYearly(now, date time.Time) (string, error) {
	result := date
	for {
		result = result.AddDate(1, 0, 0)
		if afterNow(result, now) {
			break
		}
	}

	return result.Format(dateFormat), nil
}

// nextDateWeekly обрабатывает еженедельные повторения (задание со звездочкой)
func nextDateWeekly(now, date time.Time, parts []string) (string, error) {
	if len(parts) < 2 {
		return "", fmt.Errorf("не указаны дни недели для правила 'w'")
	}

	// Парсим дни недели
	days, err := parseDaysOfWeek(parts[1])
	if err != nil {
		return "", err
	}

	// Ищем ближайший подходящий день
	result := date
	for i := 0; i < 365*2; i++ { // ограничим поиск 2 годами
		result = result.AddDate(0, 0, 1)

		// Проверяем день недели (воскресенье = 0, понедельник = 1, ...)
		weekday := int(result.Weekday())
		if weekday == 0 {
			weekday = 7 // преобразуем воскресенье в 7
		}

		if days[weekday] && afterNow(result, now) {
			return result.Format(dateFormat), nil
		}
	}

	return "", fmt.Errorf("не удалось найти следующую дату")
}

// nextDateMonthly обрабатывает ежемесячные повторения (задание со звездочкой)
func nextDateMonthly(now, date time.Time, parts []string) (string, error) {
	if len(parts) < 2 {
		return "", fmt.Errorf("не указаны дни месяца для правила 'm'")
	}

	// Парсим дни месяца
	days, err := parseDaysOfMonth(parts[1])
	if err != nil {
		return "", err
	}

	// Парсим месяцы (если указаны)
	var months [13]bool
	for i := 1; i <= 12; i++ {
		months[i] = true // по умолчанию все месяцы
	}

	if len(parts) > 2 {
		months, err = parseMonths(parts[2])
		if err != nil {
			return "", err
		}
	}

	// Ищем ближайший подходящий день
	result := date
	for i := 0; i < 366*5; i++ { // ограничим поиск 5 годами
		result = result.AddDate(0, 0, 1)

		// Получаем день и месяц
		day := result.Day()
		month := int(result.Month())

		// Проверяем специальные дни (последний, предпоследний)
		lastDay := lastDayOfMonth(result.Year(), result.Month())
		var validDay bool

		if days[0] && day == lastDay { // -1 (последний день)
			validDay = true
		} else if days[-1] && day == lastDay-1 { // -2 (предпоследний день)
			validDay = true
		} else if days[day] {
			validDay = true
		}

		if validDay && months[month] && afterNow(result, now) {
			return result.Format(dateFormat), nil
		}
	}

	return "", fmt.Errorf("не удалось найти следующую дату")
}

// parseDaysOfWeek парсит дни недели
func parseDaysOfWeek(s string) ([8]bool, error) {
	var days [8]bool // 1-7, 0 не используется

	parts := strings.Split(s, ",")
	for _, part := range parts {
		day, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil {
			return days, fmt.Errorf("неверный день недели: %s", part)
		}

		if day < 1 || day > 7 {
			return days, fmt.Errorf("день недели должен быть от 1 до 7: %d", day)
		}

		days[day] = true
	}

	return days, nil
}

// parseDaysOfMonth парсит дни месяца
func parseDaysOfMonth(s string) (map[int]bool, error) {
	days := make(map[int]bool)

	parts := strings.Split(s, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)

		if part == "-1" {
			days[0] = true // используем 0 для последнего дня
			continue
		}

		if part == "-2" {
			days[-1] = true // используем -1 для предпоследнего дня
			continue
		}

		day, err := strconv.Atoi(part)
		if err != nil {
			return nil, fmt.Errorf("неверный день месяца: %s", part)
		}

		if day < 1 || day > 31 {
			return nil, fmt.Errorf("день месяца должен быть от 1 до 31: %d", day)
		}

		days[day] = true
	}

	return days, nil
}

// parseMonths парсит месяцы
func parseMonths(s string) ([13]bool, error) {
	var months [13]bool

	parts := strings.Split(s, ",")
	for _, part := range parts {
		month, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil {
			return months, fmt.Errorf("неверный месяц: %s", part)
		}

		if month < 1 || month > 12 {
			return months, fmt.Errorf("месяц должен быть от 1 до 12: %d", month)
		}

		months[month] = true
	}

	return months, nil
}

// lastDayOfMonth возвращает последний день месяца
func lastDayOfMonth(year int, month time.Month) int {
	// Первое число следующего месяца минус 1 день
	firstOfNextMonth := time.Date(year, month+1, 1, 0, 0, 0, 0, time.UTC)
	lastDay := firstOfNextMonth.AddDate(0, 0, -1)
	return lastDay.Day()
}

// afterNow проверяет, что дата больше now (игнорируя время)
func afterNow(date, now time.Time) bool {
	// Нормализуем даты (убираем время)
	dateNorm := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	nowNorm := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	// Дата должна быть строго больше сегодняшней
	// Если дата равна сегодняшней - это не считается "в прошлом"
	return dateNorm.After(nowNorm)
}
