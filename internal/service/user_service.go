package service

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"io"
	"maps"
	"mime/multipart"
	"net/http"
	"slices"
	"strings"

	"github.com/disintegration/imaging"
	"github.com/google/uuid"
	_ "golang.org/x/image/webp"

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

	data, err := io.ReadAll(avatarFile)
	if err != nil {
		// TODO: log error
		return "", exception.NewApiError(
			http.StatusInternalServerError, "failed to read the file",
		)
	}

	apiErr = validateContentType(data)
	if apiErr != nil {
		return "", apiErr
	}

	processedImage, contentType, ext, apiErr := processAvatar(data)
	if apiErr != nil {
		return "", apiErr
	}

	objectName := fmt.Sprintf(
		"%v/%v.%v", avatarFolderName, uuid.NewString(), ext,
	)

	err = s.gcs.Upload(ctx, processedImage, objectName, contentType)
	if err != nil {
		// TODO: log error
		return "", exception.NewApiError(
			http.StatusInternalServerError, "failed to upload file",
		)
	}

	avatarUrl := fmt.Sprintf(
		"%v/%v/%v", gcsHost, config.StorageBucketName, objectName,
	)
	cleanupCtx := context.WithoutCancel(ctx)

	apiErr = s.profileRepository.UploadAvatar(authenticatedUserId, avatarUrl)
	if apiErr != nil {
		if err := s.gcs.Delete(cleanupCtx, objectName); err != nil {
			// TODO: log message to delete orphaned object in gcs
		}
		return "", apiErr
	}

	// delete the old object if it exists
	if profile.Avatar != nil {
		prefix := fmt.Sprintf("%v/%v/", gcsHost, config.StorageBucketName)
		oldObjectName, found := strings.CutPrefix(*profile.Avatar, prefix)
		if found {
			if err := s.gcs.Delete(cleanupCtx, oldObjectName); err != nil {
				// TODO: log message to delete old object in gcs
			}
		}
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

	// nothing to delete
	if profile.Avatar == nil {
		return nil
	}

	apiErr = s.profileRepository.DeleteAvatar(authenticatedUserId)
	if apiErr != nil {
		return apiErr
	}

	prefix := fmt.Sprintf("%v/%v/", gcsHost, config.StorageBucketName)
	oldObjectName, found := strings.CutPrefix(*profile.Avatar, prefix)
	if found {
		cleanupCtx := context.WithoutCancel(ctx)
		if err := s.gcs.Delete(cleanupCtx, oldObjectName); err != nil {
			// TODO: log message to delete orphaned object in gcs
		}
	}

	return nil
}

// Checks if the content type is valid.
func validateContentType(
	data []byte,
) *exception.ApiError {
	if len(data) == 0 {
		return exception.NewApiError(
			http.StatusBadRequest, "the file is empty",
		)
	}

	contentType := http.DetectContentType(data)
	if _, ok := allowedImageTypes[contentType]; !ok {
		values := slices.Sorted(maps.Values(allowedImageTypes))
		errMessage := fmt.Sprintf(
			"unsupported image type. Supported types: [%v]",
			strings.Join(values, ", "),
		)
		return exception.NewApiError(
			http.StatusUnsupportedMediaType, errMessage,
		)
	}

	return nil
}

// Removes metadata and resizes the avatar image.
func processAvatar(
	data []byte,
) (*bytes.Buffer, string, string, *exception.ApiError) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		// TODO: log error
		return nil, "", "", exception.NewApiError(
			http.StatusBadRequest, "failed to decode the file",
		)
	}
	if cfg.Width*cfg.Height > 25_000_000 {
		return nil, "", "", exception.NewApiError(
			http.StatusRequestEntityTooLarge, "the file dimensions are too large",
		)
	}

	img, err := imaging.Decode(
		bytes.NewReader(data), imaging.AutoOrientation(true),
	)
	if err != nil {
		// TODO: log error
		return nil, "", "", exception.NewApiError(
			http.StatusBadRequest, "failed to decode the file",
		)
	}

	square := imaging.Fill(img, 512, 512, imaging.Center, imaging.Lanczos)
	flat := imaging.Overlay(
		imaging.New(512, 512, color.White), square, image.Point{}, 1,
	)
	out := new(bytes.Buffer)

	err = imaging.Encode(out, flat, imaging.JPEG)
	if err != nil {
		// TODO: log error
		return nil, "", "", exception.NewApiError(
			http.StatusInternalServerError, "failed to process file",
		)
	}

	contentType := "image/jpeg"
	ext, ok := allowedImageTypes[contentType]
	if !ok {
		return nil, "", "", exception.NewApiError(
			http.StatusInternalServerError, "file extension is not in allowed list",
		)
	}

	return out, contentType, ext, nil
}
