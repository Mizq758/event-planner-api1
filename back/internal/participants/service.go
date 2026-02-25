package participants

import (
    "context"
    "errors"
    "search-job/internal/models"
)

type Service struct {
    repo *Repo
}

func NewService(repo *Repo) *Service {
    return &Service{repo: repo}
}

// AddParticipant добавляет участника к событию
func (s *Service) AddParticipant(ctx context.Context, eventID int64, req models.ParticipantCreate) (*models.Participant, error) {
    // Базовая валидация
    if req.Name == "" {
        return nil, errors.New("name is required")
    }

    return s.repo.Create(ctx, eventID, req)
}

// ListParticipants возвращает список участников события
func (s *Service) ListParticipants(ctx context.Context, eventID int64, page, limit int) ([]models.Participant, int, error) {
    if page < 1 {
        page = 1
    }
    if limit < 1 {
        limit = 10
    }
    if limit > 100 {
        limit = 100
    }

    return s.repo.List(ctx, eventID, page, limit)
}

// RemoveParticipant удаляет участника из события
func (s *Service) RemoveParticipant(ctx context.Context, eventID, participantID int64) error {
    // Проверяем, что участник существует и принадлежит этому событию
    participant, err := s.repo.GetByID(ctx, participantID)
    if err != nil {
        return errors.New("participant not found")
    }

    if participant.EventID != eventID {
        return errors.New("participant does not belong to this event")
    }

    return s.repo.Delete(ctx, eventID, participantID)
}