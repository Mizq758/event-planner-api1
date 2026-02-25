package participants

import (
    "net/http"
    "search-job/internal/middleware"
    "search-job/internal/models"
    "strconv"

    "github.com/labstack/echo/v4"
)

type Handler struct {
    service *Service
}

func NewHandler(service *Service) *Handler {
    return &Handler{service: service}
}

// AddParticipant добавляет участника к событию
// POST /api/v1/events/:id/participants
func (h *Handler) AddParticipant(c echo.Context) error {
    // Получаем ID события из URL
    eventID, err := strconv.ParseInt(c.Param("id"), 10, 64)
    if err != nil {
        return c.JSON(http.StatusBadRequest, map[string]interface{}{
            "error":  "invalid event ID",
            "status": "error",
        })
    }

    // Биндим запрос
    var req models.ParticipantCreate
    if err := c.Bind(&req); err != nil {
        return c.JSON(http.StatusBadRequest, map[string]interface{}{
            "error":  "invalid request format",
            "status": "error",
        })
    }

    // Добавляем участника
    participant, err := h.service.AddParticipant(c.Request().Context(), eventID, req)
    if err != nil {
        return c.JSON(http.StatusBadRequest, map[string]interface{}{
            "error":  err.Error(),
            "status": "error",
        })
    }

    return c.JSON(http.StatusCreated, map[string]interface{}{
        "object": participant,
        "status": "success",
    })
}

// ListParticipants возвращает список участников события
// GET /api/v1/events/:id/participants
func (h *Handler) ListParticipants(c echo.Context) error {
    // Получаем ID события из URL
    eventID, err := strconv.ParseInt(c.Param("id"), 10, 64)
    if err != nil {
        return c.JSON(http.StatusBadRequest, map[string]interface{}{
            "error":  "invalid event ID",
            "status": "error",
        })
    }

    // Парсинг пагинации
    page, _ := strconv.Atoi(c.QueryParam("page"))
    if page < 1 {
        page = 1
    }

    limit, _ := strconv.Atoi(c.QueryParam("limit"))
    if limit < 1 {
        limit = 10
    }

    participants, total, err := h.service.ListParticipants(c.Request().Context(), eventID, page, limit)
    if err != nil {
        return c.JSON(http.StatusInternalServerError, map[string]interface{}{
            "error":  "failed to fetch participants",
            "status": "error",
        })
    }

    totalPages := (total + limit - 1) / limit
    if totalPages < 1 {
        totalPages = 1
    }

    return c.JSON(http.StatusOK, map[string]interface{}{
        "items":       participants,
        "total":       total,
        "page":        page,
        "limit":       limit,
        "total_pages": totalPages,
        "status":      "success",
    })
}

// RemoveParticipant удаляет участника из события
// DELETE /api/v1/events/:id/participants/:participantId
func (h *Handler) RemoveParticipant(c echo.Context) error {
    // Получаем ID события из URL
    eventID, err := strconv.ParseInt(c.Param("id"), 10, 64)
    if err != nil {
        return c.JSON(http.StatusBadRequest, map[string]interface{}{
            "error":  "invalid event ID",
            "status": "error",
        })
    }

    // Получаем ID участника из URL
    participantID, err := strconv.ParseInt(c.Param("participantId"), 10, 64)
    if err != nil {
        return c.JSON(http.StatusBadRequest, map[string]interface{}{
            "error":  "invalid participant ID",
            "status": "error",
        })
    }

    // Проверяем, что пользователь владеет событием (это будет делать middleware)
    userID := middleware.GetUserID(c)
    if userID == 0 {
        return c.JSON(http.StatusUnauthorized, map[string]interface{}{
            "error":  "unauthorized",
            "status": "error",
        })
    }

    // Удаляем участника
    err = h.service.RemoveParticipant(c.Request().Context(), eventID, participantID)
    if err != nil {
        return c.JSON(http.StatusNotFound, map[string]interface{}{
            "error":  err.Error(),
            "status": "error",
        })
    }

    return c.JSON(http.StatusNoContent, nil)
}