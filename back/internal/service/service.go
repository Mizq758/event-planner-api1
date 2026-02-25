package service

import (
        "search-job/internal/events"
        "github.com/labstack/echo/v4"
)

const (
        InvalidParams       = "invalid params"
        InternalServerError = "internal error"
        NotFound            = "not found"
        Conflict            = "conflict"
)

type Service struct {
        logger     echo.Logger
        eventsRepo *events.Repo
}

func NewService(logger echo.Logger, eventsRepo *events.Repo) *Service {
        return &Service{
                logger:     logger,
                eventsRepo: eventsRepo,
        }
}

// Response структура для ответов
type Response struct {
        Object       interface{} `json:"object,omitempty"`
        Items        interface{} `json:"items,omitempty"`
        Total        int         `json:"total,omitempty"`
        Page         int         `json:"page,omitempty"`
        Limit        int         `json:"limit,omitempty"`
        TotalPages   int         `json:"total_pages,omitempty"`
        ErrorMessage string      `json:"error,omitempty"`
        Status       string      `json:"status,omitempty"`
}

func (r *Response) Error() string {
        return r.ErrorMessage
}

// NewError создает ошибку
func (s *Service) NewError(err string) (int, *Response) {
        statusCode := 400
        switch err {
        case InvalidParams:
                statusCode = 400
        case NotFound:
                statusCode = 404
        case Conflict:
                statusCode = 409
        case InternalServerError:
                statusCode = 500
        }
        return statusCode, &Response{
                ErrorMessage: err,
                Status:      "error",
        }
}

// SuccessResponse для успешных ответов
func (s *Service) SuccessResponse(object interface{}) *Response {
        return &Response{
                Object: object,
                Status: "success",
        }
}

// ListResponse для ответов со списком
func (s *Service) ListResponse(items interface{}, total, page, limit int) *Response {
        totalPages := (total + limit - 1) / limit
        if totalPages < 1 {
                totalPages = 1
        }
        return &Response{
                Items:      items,
                Total:      total,
                Page:       page,
                Limit:      limit,
                TotalPages: totalPages,
                Status:     "success",
        }
}