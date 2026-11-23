package model

import "time"

type Profile struct {
	Id        int
	UserId    int `db:"user_id"`
	Avatar    *string
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}
