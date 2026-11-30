package model

type ProfileWithUser struct {
	Profile
	Username string `json:"username"`
}
