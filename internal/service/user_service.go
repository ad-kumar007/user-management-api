package service

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/user-api/db/sqlc"
	"github.com/user-api/internal/logger"
	"github.com/user-api/internal/models"
	"github.com/user-api/internal/repository"
	"go.uber.org/zap"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrInvalidInput = errors.New("invalid input")
)

type UserService interface {
	CreateUser(ctx context.Context, req models.CreateUserRequest) (*models.UserResponse, error)
	GetUserByID(ctx context.Context, id int32) (*models.UserWithAgeResponse, error)
	ListUsers(ctx context.Context, page, pageSize int) (*models.PaginatedUsersResponse, error)
	UpdateUser(ctx context.Context, id int32, req models.UpdateUserRequest) (*models.UserResponse, error)
	DeleteUser(ctx context.Context, id int32) error
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) CreateUser(ctx context.Context, req models.CreateUserRequest) (*models.UserResponse, error) {
	dob, err := models.ParseDate(req.DOB)
	if err != nil {
		return nil, ErrInvalidInput
	}

	user, err := s.repo.Create(ctx, req.Name, dob)
	if err != nil {
		logger.Log.Error("failed to create user", zap.Error(err))
		return nil, err
	}

	logger.Log.Info("user created", zap.Int32("id", user.ID), zap.String("name", user.Name))

	return &models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  models.FormatDate(user.Dob),
	}, nil
}

func (s *userService) GetUserByID(ctx context.Context, id int32) (*models.UserWithAgeResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		logger.Log.Error("failed to get user", zap.Int32("id", id), zap.Error(err))
		return nil, err
	}

	return &models.UserWithAgeResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  models.FormatDate(user.Dob),
		Age:  CalculateAge(user.Dob),
	}, nil
}

func (s *userService) ListUsers(ctx context.Context, page, pageSize int) (*models.PaginatedUsersResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	offset := (page - 1) * pageSize

	users, err := s.repo.List(ctx, int32(pageSize), int32(offset))
	if err != nil {
		logger.Log.Error("failed to list users", zap.Error(err))
		return nil, err
	}

	total, err := s.repo.Count(ctx)
	if err != nil {
		logger.Log.Error("failed to count users", zap.Error(err))
		return nil, err
	}

	usersWithAge := make([]models.UserWithAgeResponse, len(users))
	for i, user := range users {
		usersWithAge[i] = models.UserWithAgeResponse{
			ID:   user.ID,
			Name: user.Name,
			DOB:  models.FormatDate(user.Dob),
			Age:  CalculateAge(user.Dob),
		}
	}

	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}

	return &models.PaginatedUsersResponse{
		Users:      usersWithAge,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

func (s *userService) UpdateUser(ctx context.Context, id int32, req models.UpdateUserRequest) (*models.UserResponse, error) {
	dob, err := models.ParseDate(req.DOB)
	if err != nil {
		return nil, ErrInvalidInput
	}

	// Check if user exists first
	_, err = s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	user, err := s.repo.Update(ctx, id, req.Name, dob)
	if err != nil {
		logger.Log.Error("failed to update user", zap.Int32("id", id), zap.Error(err))
		return nil, err
	}

	logger.Log.Info("user updated", zap.Int32("id", user.ID), zap.String("name", user.Name))

	return &models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  models.FormatDate(user.Dob),
	}, nil
}

func (s *userService) DeleteUser(ctx context.Context, id int32) error {
	// Check if user exists first
	_, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrUserNotFound
		}
		return err
	}

	err = s.repo.Delete(ctx, id)
	if err != nil {
		logger.Log.Error("failed to delete user", zap.Int32("id", id), zap.Error(err))
		return err
	}

	logger.Log.Info("user deleted", zap.Int32("id", id))
	return nil
}

// CalculateAge calculates age from date of birth
// Handles edge case where birthday hasn't occurred yet this year
func CalculateAge(dob time.Time) int {
	now := time.Now()
	return CalculateAgeAtDate(dob, now)
}

// CalculateAgeAtDate calculates age at a specific date (useful for testing)
func CalculateAgeAtDate(dob, at time.Time) int {
	years := at.Year() - dob.Year()

	// Check if birthday hasn't occurred yet this year
	if at.Month() < dob.Month() || (at.Month() == dob.Month() && at.Day() < dob.Day()) {
		years--
	}

	if years < 0 {
		return 0
	}

	return years
}

func UserToResponse(user sqlc.User) models.UserResponse {
	return models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  models.FormatDate(user.Dob),
	}
}

func UserToResponseWithAge(user sqlc.User) models.UserWithAgeResponse {
	return models.UserWithAgeResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  models.FormatDate(user.Dob),
		Age:  CalculateAge(user.Dob),
	}
}
