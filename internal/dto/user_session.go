package dto

type UserSession struct {
	Email        string  `json:"email"`
	Username     string  `json:"username"`
	Avatar       *string `json:"avatar"`
	AccessToken  string  `json:"accessToken"`
	RefreshToken string  `json:"-"`
}
