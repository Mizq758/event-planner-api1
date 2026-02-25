package auth

import (
    "net/http"
    "search-job/internal/models"
    "github.com/labstack/echo/v4"
)

type Handler struct {
    service *Service
}

func NewHandler(service *Service) *Handler {
    return &Handler{service: service}
}

// Register обработчик регистрации
// POST /api/v1/auth/register
func (h *Handler) Register(c echo.Context) error {
    var req models.RegisterRequest
    
    if err := c.Bind(&req); err != nil {
        return c.JSON(http.StatusBadRequest, map[string]interface{}{
            "error":  "invalid request format",
            "status": "error",
        })
    }

    // Базовая валидация
    if req.Email == "" {
        return c.JSON(http.StatusBadRequest, map[string]interface{}{
            "error":  "email is required",
            "status": "error",
        })
    }
    if req.Password == "" || len(req.Password) < 6 {
        return c.JSON(http.StatusBadRequest, map[string]interface{}{
            "error":  "password must be at least 6 characters",
            "status": "error",
        })
    }

    response, err := h.service.Register(c.Request().Context(), req)
    if err != nil {
        return c.JSON(http.StatusBadRequest, map[string]interface{}{
            "error":  err.Error(),
            "status": "error",
        })
    }

    return c.JSON(http.StatusCreated, map[string]interface{}{
        "object": response,
        "status": "success",
    })
}

// Login обработчик входа
// POST /api/v1/auth/login
func (h *Handler) Login(c echo.Context) error {
    var req models.LoginRequest
    
    if err := c.Bind(&req); err != nil {
        return c.JSON(http.StatusBadRequest, map[string]interface{}{
            "error":  "invalid request format",
            "status": "error",
        })
    }

    // Базовая валидация
    if req.Email == "" {
        return c.JSON(http.StatusBadRequest, map[string]interface{}{
            "error":  "email is required",
            "status": "error",
        })
    }
    if req.Password == "" {
        return c.JSON(http.StatusBadRequest, map[string]interface{}{
            "error":  "password is required",
            "status": "error",
        })
    }

    response, err := h.service.Login(c.Request().Context(), req)
    if err != nil {
        return c.JSON(http.StatusUnauthorized, map[string]interface{}{
            "error":  err.Error(),
            "status": "error",
        })
    }

    return c.JSON(http.StatusOK, map[string]interface{}{
        "object": response,
        "status": "success",
    })
}

// GetProfile обработчик получения профиля (для теста)
// GET /api/v1/auth/profile
func (h *Handler) GetProfile(c echo.Context) error {
    userID := c.Get("user_id").(int64)
    
    user, err := h.service.GetUserByID(c.Request().Context(), userID)
    if err != nil {
        return c.JSON(http.StatusNotFound, map[string]interface{}{
            "error":  "user not found",
            "status": "error",
        })
    }

    // Убираем хеш пароля
    user.PasswordHash = ""

    return c.JSON(http.StatusOK, map[string]interface{}{
        "object": user,
        "status": "success",
    })
}