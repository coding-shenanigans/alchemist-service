package dto

import "github.com/coding-shenanigans/alchemist-service/internal/model"

type GetUserProfileResponse struct {
	Profile *model.ProfileWithUser `json:"profile"`
}
