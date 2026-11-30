package service

import (
	"fmt"
	"net/http"

	"github.com/coding-shenanigans/alchemist-service/internal/exception"
	"github.com/coding-shenanigans/alchemist-service/internal/model"
	"github.com/coding-shenanigans/alchemist-service/internal/repository"
)

const queryMinLength = 3

type UserService struct {
	userRepository    *repository.UserRepository
	profileRepository *repository.ProfileRepository
}

func NewUserService(
	userRepository *repository.UserRepository,
	profileRepository *repository.ProfileRepository,
) *UserService {
	return &UserService{
		userRepository:    userRepository,
		profileRepository: profileRepository,
	}
}

func (s *UserService) GetUserProfile(
	username string,
) (*model.ProfileWithUser, *exception.ApiError) {
	user, apiErr := s.userRepository.GetUserByUsername(username)
	if apiErr != nil {
		return nil, apiErr
	}

	profile, apiErr := s.profileRepository.GetProfile(user.Id)
	if apiErr != nil {
		return nil, apiErr
	}

	return profile, nil
}

func (s *UserService) ListUsers(
	q string, pageSize int, lastId int,
) ([]*model.User, bool, *exception.ApiError) {
	if len(q) < queryMinLength {
		return nil, false, exception.NewApiError(
			http.StatusBadRequest,
			fmt.Sprintf(
				"the search query should have at least %d characters", queryMinLength,
			),
		)
	}

	// `pageSize+1` is used to check if there is a next page.
	users, apiErr := s.userRepository.ListUsers(q, pageSize+1, lastId)
	if apiErr != nil {
		return nil, false, apiErr
	}

	hasNextPage := false
	if len(users) > pageSize {
		hasNextPage = true
		users = users[:pageSize]
	}

	return users, hasNextPage, nil
}
