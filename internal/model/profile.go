package model

import "time"

type Profile struct {
	Id        int       `json:"id"`
	UserId    int       `json:"userId" db:"user_id"`
	Avatar    *string   `json:"avatar"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt time.Time `json:"updatedAt" db:"updated_at"`
}
