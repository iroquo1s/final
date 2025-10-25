package api

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
)

// JWTClaims структура для хранения данных в JWT токене
type JWTClaims struct {
	PasswordHash string `json:"pwd_hash"`
	jwt.RegisteredClaims
}

// authMiddleware проверяет аутентификацию пользователя
func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Проверяем, требуется ли аутентификация
		password := os.Getenv("TODO_PASSWORD")
		if password == "" {
			// Аутентификация не требуется
			next(w, r)
			return
		}

		// Получаем токен из куки
		var tokenString string
		cookie, err := r.Cookie("token")
		if err == nil {
			tokenString = cookie.Value
		}

		// Если токена нет, проверяем заголовок Authorization
		if tokenString == "" {
			authHeader := r.Header.Get("Authorization")
			if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
				tokenString = authHeader[7:]
			}
		}

		// Валидируем токен
		valid, err := validateToken(tokenString, password)
		if err != nil || !valid {
			http.Error(w, "Требуется аутентификация", http.StatusUnauthorized)
			return
		}

		// Пользователь аутентифицирован
		next(w, r)
	})
}

// validateToken проверяет JWT токен
func validateToken(tokenString, password string) (bool, error) {
	if tokenString == "" {
		return false, nil
	}

	// Парсим токен
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		// Проверяем алгоритм подписи
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("неожиданный метод подписи: %v", token.Header["alg"])
		}
		return []byte(getJWTSecret()), nil
	})

	if err != nil {
		return false, err
	}

	if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
		// Проверяем, что хэш пароля в токене соответствует текущему паролю
		err := bcrypt.CompareHashAndPassword([]byte(claims.PasswordHash), []byte(password))
		return err == nil, nil
	}

	return false, nil
}

// generateToken создает новый JWT токен
func generateToken(password string) (string, error) {
	// Создаем хэш пароля для хранения в токене
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	// Создаем claims
	claims := JWTClaims{
		PasswordHash: string(passwordHash),
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(8 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	// Создаем токен
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Подписываем токен
	tokenString, err := token.SignedString([]byte(getJWTSecret()))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// getJWTSecret возвращает секрет для подписи JWT
func getJWTSecret() string {
	secret := os.Getenv("TODO_JWT_SECRET")
	if secret == "" {
		// Используем пароль по умолчанию, если секрет не указан
		return "todo-app-secret-key"
	}
	return secret
}
