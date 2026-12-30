package model

type User struct {
	ID           int64  `json:"id"`
	Name         string `json:"name"`
	Age          int    `json:"age"`
	UserName     string `json:"username"`
	PasswordHash string `json:"-"`
	Role         string `json:"role"`
}
