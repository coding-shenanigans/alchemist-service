package handler

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/dustin/go-humanize"
	"github.com/gin-gonic/gin"

	"github.com/coding-shenanigans/alchemist-service/internal/constant"
	"github.com/coding-shenanigans/alchemist-service/internal/domain"
	"github.com/coding-shenanigans/alchemist-service/internal/dto"
	"github.com/coding-shenanigans/alchemist-service/internal/service"
)

const avatarFormFieldName = "avatar"

type userHandler struct {
	userService *service.UserService
}

func newUserHandler(userService *service.UserService) *userHandler {
	return &userHandler{userService: userService}
}

func (h *userHandler) getUserProfile(c *gin.Context) {
	username := c.Param("username")

	profile, apiErr := h.userService.GetUserProfile(username)
	if apiErr != nil {
		c.JSON(apiErr.Status(), dto.NewErrorResponseFromApiError(apiErr))
		return
	}

	res := &dto.GetUserProfileResponse{Profile: profile}
	c.JSON(http.StatusOK, res)
}

func (h *userHandler) listUsers(c *gin.Context) {
	q := c.Query("q")

	pageSize, err := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	if err != nil {
		status := http.StatusBadRequest
		c.JSON(status, dto.NewErrorResponse(status, "invalid page size"))
		return
	}

	pageToken := c.Query("pageToken")
	pageCursor := &domain.UserPageCursor{Q: q, PageSize: pageSize, LastId: 0}
	if pageToken != "" {
		pageCursor, err = decodePageToken(pageToken)
		if err != nil {
			status := http.StatusBadRequest
			c.JSON(status, dto.NewErrorResponse(status, "invalid page token"))
			return
		}

		if pageCursor.Q != q || pageCursor.PageSize != pageSize {
			status := http.StatusBadRequest
			errMessage := "page token doesn't match the query params"
			c.JSON(status, dto.NewErrorResponse(status, errMessage))
			return
		}
	}

	users, hasNextPage, apiErr := h.userService.ListUsers(
		pageCursor.Q, pageCursor.PageSize, pageCursor.LastId,
	)
	if apiErr != nil {
		c.JSON(apiErr.Status(), dto.NewErrorResponseFromApiError(apiErr))
		return
	}

	userResults := make([]*dto.UserResult, len(users))
	for i, user := range users {
		userResults[i] = &dto.UserResult{
			Username: user.Username,
			Avatar:   user.Avatar,
		}
		pageCursor.LastId = user.UserId
	}

	res := &dto.ListUsersResponse{Users: userResults}
	if hasNextPage {
		nextPageToken, err := encodePageToken(pageCursor)
		if err != nil {
			status := http.StatusInternalServerError
			errMessage := "failed to create next page token"
			c.JSON(status, dto.NewErrorResponse(status, errMessage))
			return
		}

		res.NextPageToken = nextPageToken
	}

	c.JSON(http.StatusOK, res)
}

func (h *userHandler) uploadAvatar(c *gin.Context) {
	// Protects memory and disk by rejecting oversized requests early
	c.Request.Body = http.MaxBytesReader(
		c.Writer, c.Request.Body, constant.MaxImageSizeBuffered,
	)

	avatarFileHeader, err := c.FormFile(avatarFormFieldName)
	if err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			status := http.StatusRequestEntityTooLarge
			errMessage := fmt.Sprintf(
				"file size exceeds the %v limit",
				humanize.IBytes(constant.MaxImageSize),
			)
			c.JSON(status, dto.NewErrorResponse(status, errMessage))
			return
		}

		status := http.StatusBadRequest
		errMessage := fmt.Sprintf(
			"missing or invalid %q field", avatarFormFieldName,
		)
		c.JSON(status, dto.NewErrorResponse(status, errMessage))
		return
	}

	if avatarFileHeader.Size > constant.MaxImageSize {
		status := http.StatusRequestEntityTooLarge
		errMessage := fmt.Sprintf(
			"file size exceeds the %v limit", humanize.IBytes(constant.MaxImageSize),
		)
		c.JSON(status, dto.NewErrorResponse(status, errMessage))
		return
	}

	avatarFile, err := avatarFileHeader.Open()
	if err != nil {
		status := http.StatusInternalServerError
		c.JSON(status, dto.NewErrorResponse(status, "failed to read the file"))
		return
	}
	defer avatarFile.Close()

	authenticatedUserId := c.GetInt(constant.AuthenticatedUserId)
	username := c.Param("username")

	avatarUrl, apiErr := h.userService.UploadAvatar(
		c.Request.Context(), authenticatedUserId, username, avatarFile,
	)
	if apiErr != nil {
		c.JSON(apiErr.Status(), dto.NewErrorResponseFromApiError(apiErr))
		return
	}

	res := &dto.UploadAvatarResponse{AvatarUrl: avatarUrl}
	c.JSON(http.StatusOK, res)
}

func (h *userHandler) deleteAvatar(c *gin.Context) {
	authenticatedUserId := c.GetInt(constant.AuthenticatedUserId)
	username := c.Param("username")

	apiErr := h.userService.DeleteAvatar(
		c.Request.Context(), authenticatedUserId, username,
	)
	if apiErr != nil {
		c.JSON(apiErr.Status(), dto.NewErrorResponseFromApiError(apiErr))
		return
	}

	c.JSON(http.StatusNoContent, nil)
}

func encodePageToken(pageCursor *domain.UserPageCursor) (string, error) {
	data, err := json.Marshal(pageCursor)
	if err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(data), nil
}

func decodePageToken(pageToken string) (*domain.UserPageCursor, error) {
	data, err := base64.RawURLEncoding.DecodeString(pageToken)
	if err != nil {
		return nil, err
	}

	param := new(domain.UserPageCursor)
	if err := json.Unmarshal(data, param); err != nil {
		return nil, err
	}

	return param, nil
}
