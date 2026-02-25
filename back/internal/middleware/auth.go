package middleware

import (
    "net/http"
    "search-job/internal/auth"
    "strings"

    "github.com/labstack/echo/v4"
)

// AuthMiddleware проверяет JWT токен в заголовке Authorization
func AuthMiddleware(authService *auth.Service) echo.MiddlewareFunc {
    return func(next echo.HandlerFunc) echo.HandlerFunc {
        return func(c echo.Context) error {
            // Получаем заголовок Authorization
            authHeader := c.Request().Header.Get("Authorization")
            if authHeader == "" {
                return c.JSON(http.StatusUnauthorized, map[string]interface{}{
                    "error":   "authorization header required",
                    "status":  "error",
                })
            }

            // Проверяем формат: Bearer <token>
            parts := strings.Split(authHeader, " ")
            if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
                return c.JSON(http.StatusUnauthorized, map[string]interface{}{
                    "error":   "invalid authorization header format. Use: Bearer <token>",
                    "status":  "error",
                })
            }

            token := parts[1]

            // Валидируем токен
            userID, err := auth.ValidateToken(token)
            if err != nil {
                return c.JSON(http.StatusUnauthorized, map[string]interface{}{
                    "error":   "invalid or expired token",
                    "status":  "error",
                })
            }

            // Проверяем, что пользователь существует
            user, err := authService.GetUserByID(c.Request().Context(), userID)
            if err != nil || user == nil {
                return c.JSON(http.StatusUnauthorized, map[string]interface{}{
                    "error":   "user not found",
                    "status":  "error",
                })
            }

            // Сохраняем user_id и user в контексте для использования в хендлерах
            c.Set("user_id", userID)
            c.Set("user", user)

            return next(c)
        }
    }
}

// GetUserID извлекает user_id из контекста
func GetUserID(c echo.Context) int64 {
    userID, ok := c.Get("user_id").(int64)
    if !ok {
        return 0
    }
    return userID
}