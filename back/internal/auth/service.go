package auth

import (
    "context"
    "errors"
    "search-job/internal/models"
    "golang.org/x/crypto/bcrypt"
)

type Service struct {
    repo *Repo
}

func NewService(repo *Repo) *Service {
    return &Service{repo: repo}
}

// Register регистрация нового пользователя
func (s *Service) Register(ctx context.Context, req models.RegisterRequest) (*models.AuthResponse, error) {
    // Проверяем, не существует ли уже пользователь
    existingUser, err := s.repo.GetUserByEmail(ctx, req.Email)
    if err == nil && existingUser != nil {
        return nil, errors.New("user with this email already exists")
    }

    // Хешируем пароль
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
    if err != nil {
        return nil, errors.New("failed to hash password")
    }

    // Создаём пользователя
    user, err := s.repo.CreateUser(ctx, req.Email, string(hashedPassword))
    if err != nil {
        return nil, err
    }

    // Генерируем токен
    token, err := GenerateToken(user.ID)
    if err != nil {
        return nil, errors.New("failed to generate token")
    }

    // Убираем хеш пароля из ответа
    user.PasswordHash = ""

    return &models.AuthResponse{
        Token: token,
        User:  *user,
    }, nil
}

// Login вход пользователя
func (s *Service) Login(ctx context.Context, req models.LoginRequest) (*models.AuthResponse, error) {
    // Ищем пользователя по email
    user, err := s.repo.GetUserByEmail(ctx, req.Email)
    if err != nil {
        return nil, errors.New("invalid email or password")
    }

    // Проверяем пароль
    err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
    if err != nil {
        return nil, errors.New("invalid email or password")
    }

    // Генерируем токен
    token, err := GenerateToken(user.ID)
    if err != nil {
        return nil, errors.New("failed to generate token")
    }

    // Убираем хеш пароля из ответа
    user.PasswordHash = ""

    return &models.AuthResponse{
        Token: token,
        User:  *user,
    }, nil
}

// GetUserByID получает пользователя по ID (для middleware)
func (s *Service) GetUserByID(ctx context.Context, id int64) (*models.User, error) {
    return s.repo.GetUserByID(ctx, id)
}