package service

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"mime/multipart"
	"net/http"
	"slices"
	"strings"

	"github.com/google/uuid"

	"github.com/coding-shenanigans/alchemist-service/internal/blobstore"
	"github.com/coding-shenanigans/alchemist-service/internal/config"
	"github.com/coding-shenanigans/alchemist-service/internal/exception"
	"github.com/coding-shenanigans/alchemist-service/internal/model"
	"github.com/coding-shenanigans/alchemist-service/internal/repository"
)

const (
	queryMinLength   = 3
	avatarFolderName = "avatars"
	gcsHost          = "https://storage.googleapis.com"
)

var allowedImageTypes = map[string]string{
	"image/jpeg": "jpg",
	"image/png":  "png",
	"image/webp": "webp",
}

type UserService struct {
	userRepository    *repository.UserRepository
	profileRepository *repository.ProfileRepository
	gcs               *blobstore.CloudStorage
}

func NewUserService(
	userRepository *repository.UserRepository,
	profileRepository *repository.ProfileRepository,
	gcs *blobstore.CloudStorage,
) *UserService {
	return &UserService{
		userRepository:    userRepository,
		profileRepository: profileRepository,
		gcs:               gcs,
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
) ([]*model.ProfileWithUser, bool, *exception.ApiError) {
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

func (s *UserService) UploadAvatar(
	ctx context.Context,
	authenticatedUserId int,
	username string,
	avatarFile multipart.File,
) (string, *exception.ApiError) {
	user, apiErr := s.userRepository.GetUserByUsername(username)
	if apiErr != nil {
		return "", apiErr
	}

	if user.Id != authenticatedUserId {
		return "", exception.NewApiError(
			http.StatusForbidden,
			"you do not have permission to modify this user's data",
		)
	}

	profile, apiErr := s.profileRepository.GetProfile(authenticatedUserId)
	if apiErr != nil {
		return "", apiErr
	}

	br, contentType, ext, apiErr := validateContentType(avatarFile)
	if apiErr != nil {
		return "", apiErr
	}

	objectName := fmt.Sprintf(
		"%v/%v.%v", avatarFolderName, uuid.NewString(), ext,
	)

	err := s.gcs.Upload(ctx, br, objectName, contentType)
	if err != nil {
		return "", exception.NewApiError(
			http.StatusInternalServerError, "failed to upload file",
		)
	}

	avatarUrl := fmt.Sprintf(
		"%v/%v/%v", gcsHost, config.StorageBucketName, objectName,
	)

	apiErr = s.profileRepository.UploadAvatar(authenticatedUserId, avatarUrl)
	if apiErr != nil {
		return "", apiErr
	}

	// delete the old object if it exists
	if profile.Avatar != nil {
		// ignore errors when cleaning up old gcs objects
		oldObjectName, _ := strings.CutPrefix(
			*profile.Avatar,
			fmt.Sprintf("%v/%v/", gcsHost, config.StorageBucketName),
		)
		_ = s.gcs.Delete(ctx, oldObjectName)
	}

	return avatarUrl, nil
}

func (s *UserService) DeleteAvatar(
	ctx context.Context, authenticatedUserId int, username string,
) *exception.ApiError {
	user, apiErr := s.userRepository.GetUserByUsername(username)
	if apiErr != nil {
		return apiErr
	}

	if user.Id != authenticatedUserId {
		return exception.NewApiError(
			http.StatusForbidden,
			"you do not have permission to modify this user's data",
		)
	}

	profile, apiErr := s.profileRepository.GetProfile(authenticatedUserId)
	if apiErr != nil {
		return apiErr
	}

	if profile.Avatar != nil {
		apiErr := s.profileRepository.DeleteAvatar(authenticatedUserId)
		if apiErr != nil {
			return apiErr
		}

		// ignore errors when cleaning up old gcs objects
		oldObjectName, _ := strings.CutPrefix(
			*profile.Avatar,
			fmt.Sprintf("%v/%v/", gcsHost, config.StorageBucketName),
		)
		_ = s.gcs.Delete(ctx, oldObjectName)
	}

	return nil
}

// Checks if the content type is valid.
func validateContentType(
	r io.Reader,
) (*bufio.Reader, string, string, *exception.ApiError) {
	br := bufio.NewReader(r)
	head, err := br.Peek(512)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, "", "", exception.NewApiError(
			http.StatusInternalServerError, "failed to read the file",
		)
	}
	if len(head) == 0 {
		return nil, "", "", exception.NewApiError(
			http.StatusBadRequest, "the file is empty",
		)
	}

	contentType := http.DetectContentType(head)
	ext, ok := allowedImageTypes[contentType]
	if !ok {
		values := slices.Collect(maps.Values(allowedImageTypes))
		slices.Sort(values)
		allowedValues := strings.Join(values, ", ")
		errMessage := fmt.Sprintf(
			"unsupported image type. Supported types: [%v]", allowedValues,
		)
		return nil, "", "", exception.NewApiError(
			http.StatusUnsupportedMediaType, errMessage,
		)
	}

	return br, contentType, ext, nil
}
