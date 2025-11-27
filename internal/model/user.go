package model

import "time"

type User struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Password  string    `json:"password"`
	PublicKey string    `json:"public_key"`
	CreatedAt time.Time `json:"created_at"`
}
