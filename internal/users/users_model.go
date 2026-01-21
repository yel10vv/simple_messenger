package users

import "errors"

// errors
var (
	ErrExistUser    error = errors.New("exist user")
	ErrNotExistUser error = errors.New("notExist user")
	ErrExistEmail   error = errors.New("exist email")
	ErrPassInvalid  error = errors.New("pass invalid")
)

// models for Hanlders
type NewUserInput struct {
	Username string `json:"username" validate:"required,min=3,max=12,alphanum"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

type SignUserInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type UserProfile struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Image    string `json:"image"`
}

type PutUserUsername struct {
	Username string `json:"username" validate:"required,min=3,max=12,alphanum"`
}

type PutUserEmail struct {
	Email string `json:"email" validate:"required,email"`
}

type PutUserPassword struct {
	Password string `json:"password" validate:"required,min=8"`
}

type UserProfileResp struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Image    string `json:"image"`
}

type UserResp struct {
	User any `json:"user"`
}

// models for usecase
type LoginUser struct {
	ID       string
	Password []byte
}

type User struct {
	Username string `redis:"username"`
	Email    string `redis:"email"`
	Image    string `redis:"image"`
	Id       string `redis:"id"`
}

//models for repository
