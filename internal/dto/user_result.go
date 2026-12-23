package dto

type UserResult struct {
	Username string  `json:"username"`
	Avatar   *string `json:"avatar"`
}
