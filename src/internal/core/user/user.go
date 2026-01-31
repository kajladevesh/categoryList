package user

import "categorylist/src/internal/core/session"

type User struct {
	Uid      int    `json:"uid"`
	Username string `json:"username"`
	Password string `json:"password"`
	//Email    string `json:"email"`
}

type Service interface {
	LoginUser(request User) (session.LoginResponse, error)
	GetUserByToken(token string) (session.AuthResponse, error)
}
