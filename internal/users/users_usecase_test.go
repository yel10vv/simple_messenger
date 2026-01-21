//go:build unit

package users_test

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	users_test "gitlab.com/Linkimania/Me/internal/mocks/users"

	"gitlab.com/Linkimania/Me/internal/users"
	"gitlab.com/Linkimania/Me/internal/utility"
)

func TestCreateUser(t *testing.T) {
	var (
		id   = "1"
		user = &users.User{
			Username: "Gena",
			Email:    "test@",
			Id:       "1",
		}
		sessVal   = "token"
		userInput = &users.NewUserInput{
			Username: "Gena",
			Email:    "test@",
		}
	)
	cases := []struct {
		name    string
		isError bool
		before  func(*users_test.MockUserDB, *users_test.MockUserToken)
		want    string
	}{
		{
			name:    "DB error. Exist user",
			isError: true,
			before: func(db *users_test.MockUserDB, token *users_test.MockUserToken) {
				db.On("NewUser", mock.Anything, userInput.Username, userInput.Email, mock.AnythingOfType("")).Return(nil, users.ErrExistUser)
			},
		},
		{
			name:    "DB error. Exist email",
			isError: true,
			before: func(db *users_test.MockUserDB, token *users_test.MockUserToken) {
				db.On("NewUser", mock.Anything, userInput.Username, userInput.Email, mock.AnythingOfType("")).Return(nil, users.ErrExistEmail)
			},
		},
		{
			name:    "DB error. Exist user",
			isError: true,
			before: func(db *users_test.MockUserDB, token *users_test.MockUserToken) {
				db.On("NewUser", mock.Anything, userInput.Username, userInput.Email, mock.AnythingOfType("")).Return(nil, errors.New("error"))
			},
		},
		{
			name:    "Token error. Create error",
			isError: true,
			before: func(db *users_test.MockUserDB, token *users_test.MockUserToken) {
				db.On("NewUser", mock.Anything, userInput.Username, userInput.Email, mock.AnythingOfType("")).Return(user, nil)
				token.On("Create", mock.Anything, id).Return("", errors.New("Token error"))
			},
		},
		{
			name:    "Good test",
			isError: false,
			before: func(db *users_test.MockUserDB, token *users_test.MockUserToken) {
				db.On("NewUser", mock.Anything, userInput.Username, userInput.Email, mock.AnythingOfType("")).Return(user, nil)
				token.On("Create", mock.Anything, id).Return(sessVal, nil)
			},
			want: sessVal,
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			dbUser := users_test.NewMockUserDB(t)
			tokenUser := users_test.NewMockUserToken(t)
			uc := users.NewUserUseCase(dbUser, nil, tokenUser)
			if c.before != nil {
				c.before(dbUser, tokenUser)
			}
			got, err := uc.CreateUser(context.Background(), userInput)
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Error:%v", err)
			}
			if got != c.want {
				t.Fatalf("Want: %v\nGot: %v", c.want, got)
			}
		})
		if !ok {
			break
		}
	}
}

func TestLogin(t *testing.T) {
	var (
		id   = "1"
		user = &users.LoginUser{
			ID:       "1",
			Password: []byte("q"),
		}
		sessVal   = "token"
		userInput = &users.SignUserInput{
			Username: "Gena",
			Password: "12345678q",
		}
	)
	cases := []struct {
		name    string
		isError bool
		before  func(*users_test.MockUserDB, *users_test.MockUserToken)
		want    string
	}{
		{
			name:    "DB error. Not exist user",
			isError: true,
			before: func(db *users_test.MockUserDB, token *users_test.MockUserToken) {
				db.On("LoginUser", mock.Anything, userInput.Username).Return(nil, users.ErrNotExistUser)
			},
		},
		{
			name:    "DB error. Another error",
			isError: true,
			before: func(db *users_test.MockUserDB, token *users_test.MockUserToken) {
				db.On("LoginUser", mock.Anything, userInput.Username).Return(nil, errors.New("error"))
			},
		},
		{
			name:    "Password uncorrect",
			isError: true,
			before: func(db *users_test.MockUserDB, token *users_test.MockUserToken) {
				db.On("LoginUser", mock.Anything, userInput.Username).Return(user, nil)
			},
		},
		{
			name:    "Token error",
			isError: true,
			before: func(db *users_test.MockUserDB, token *users_test.MockUserToken) {
				salt := slices.Clone(user.Password)[:8]
				haspPass := utility.HashPassword([]byte(userInput.Password), salt)
				user.Password = haspPass
				db.On("LoginUser", mock.Anything, userInput.Username).Return(user, nil)
				token.On("Create", mock.Anything, id).Return("", errors.New("Token error"))
			},
		},
		{
			name:    "Good test",
			isError: false,
			before: func(db *users_test.MockUserDB, token *users_test.MockUserToken) {
				salt := slices.Clone(user.Password)[:8]
				haspPass := utility.HashPassword([]byte(userInput.Password), salt)
				user.Password = haspPass
				db.On("LoginUser", mock.Anything, userInput.Username).Return(user, nil)
				token.On("Create", mock.Anything, id).Return(sessVal, nil)
			},
			want: sessVal,
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			dbUser := users_test.NewMockUserDB(t)
			tokenUser := users_test.NewMockUserToken(t)
			uc := users.NewUserUseCase(dbUser, nil, tokenUser)
			if c.before != nil {
				c.before(dbUser, tokenUser)
			}
			got, err := uc.Login(context.Background(), userInput)
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Error:%v", err)
			}
			if got != c.want {
				t.Fatalf("Want: %v\nGot: %v", c.want, got)
			}
		})
		if !ok {
			break
		}
	}
}

func TestProfile(t *testing.T) {
	var (
		id   = uint32(1)
		user = &users.User{
			Username: "Gena",
			Email:    "test@",
			Image:    "Ava",
			Id:       "1",
		}
	)
	cases := []struct {
		name    string
		isError bool
		before  func(*users_test.MockUserDB)
		want    *users.User
	}{
		{
			name:    "DB error. Not exist user",
			isError: true,
			before: func(db *users_test.MockUserDB) {
				db.On("GetUser", mock.Anything, id).Return(nil, users.ErrNotExistUser)
			},
		},
		{
			name:    "DB error. Another error",
			isError: true,
			before: func(db *users_test.MockUserDB) {
				db.On("GetUser", mock.Anything, id).Return(nil, errors.New("error"))
			},
		},
		{
			name:    "Good test",
			isError: false,
			before: func(db *users_test.MockUserDB) {
				db.On("GetUser", mock.Anything, id).Return(user, nil)
			},
			want: user,
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			dbUser := users_test.NewMockUserDB(t)
			uc := users.NewUserUseCase(dbUser, nil, nil)
			if c.before != nil {
				c.before(dbUser)
			}
			got, err := uc.Profile(context.Background(), id)
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Error:%v", err)
			}
			if got != c.want {
				t.Fatalf("Want: %v\nGot: %v", c.want, got)
			}
		})
		if !ok {
			break
		}
	}
}

func TestChangeUsername(t *testing.T) {
	var (
		id   = uint32(1)
		user = &users.User{
			Username: "Gena",
			Email:    "test@",
			Image:    "Ava",
			Id:       "1",
		}
	)
	cases := []struct {
		name    string
		isError bool
		before  func(*users_test.MockUserDB)
		want    *users.User
	}{
		{
			name:    "DB error. Exist user",
			isError: true,
			before: func(db *users_test.MockUserDB) {
				db.On("ChangeUsername", mock.Anything, id, user.Username).Return(nil, users.ErrExistUser)
			},
		},
		{
			name:    "DB error. Another error",
			isError: true,
			before: func(db *users_test.MockUserDB) {
				db.On("ChangeUsername", mock.Anything, id, user.Username).Return(nil, errors.New("error"))
			},
		},
		{
			name:    "Good test",
			isError: false,
			before: func(db *users_test.MockUserDB) {
				db.On("ChangeUsername", mock.Anything, id, user.Username).Return(user, nil)
			},
			want: user,
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			dbUser := users_test.NewMockUserDB(t)
			uc := users.NewUserUseCase(dbUser, nil, nil)
			if c.before != nil {
				c.before(dbUser)
			}
			got, err := uc.ChangeUsername(context.Background(), id, user.Username)
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Error:%v", err)
			}
			if got != c.want {
				t.Fatalf("Want: %v\nGot: %v", c.want, got)
			}
		})
		if !ok {
			break
		}
	}
}

func TestChangeEmail(t *testing.T) {
	var (
		id   = uint32(1)
		user = &users.User{
			Username: "Gena",
			Email:    "test@",
			Image:    "Ava",
			Id:       "1",
		}
	)
	cases := []struct {
		name    string
		isError bool
		before  func(*users_test.MockUserDB)
		want    *users.User
	}{
		{
			name:    "DB error. Exist email",
			isError: true,
			before: func(db *users_test.MockUserDB) {
				db.On("ChangeEmail", mock.Anything, id, user.Email).Return(nil, users.ErrExistEmail)
			},
		},
		{
			name:    "DB error. Another error",
			isError: true,
			before: func(db *users_test.MockUserDB) {
				db.On("ChangeEmail", mock.Anything, id, user.Email).Return(nil, errors.New("error"))
			},
		},
		{
			name:    "Good test",
			isError: false,
			before: func(db *users_test.MockUserDB) {
				db.On("ChangeEmail", mock.Anything, id, user.Email).Return(user, nil)
			},
			want: user,
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			dbUser := users_test.NewMockUserDB(t)
			uc := users.NewUserUseCase(dbUser, nil, nil)
			if c.before != nil {
				c.before(dbUser)
			}
			got, err := uc.ChangeEmail(context.Background(), id, user.Email)
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Error:%v", err)
			}
			if got != c.want {
				t.Fatalf("Want: %v\nGot: %v", c.want, got)
			}
		})
		if !ok {
			break
		}
	}
}

func TestChangePassword(t *testing.T) {
	var (
		id       = uint32(1)
		password = "q"
	)
	cases := []struct {
		name    string
		isError bool
		before  func(*users_test.MockUserDB)
	}{
		{
			name:    "DB error.",
			isError: true,
			before: func(db *users_test.MockUserDB) {
				db.On("ChangePassword", mock.Anything, id, mock.Anything).Return(errors.New("error"))
			},
		},
		{
			name:    "Good test",
			isError: false,
			before: func(db *users_test.MockUserDB) {
				db.On("ChangePassword", mock.Anything, id, mock.Anything).Return(nil)
			},
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			dbUser := users_test.NewMockUserDB(t)
			uc := users.NewUserUseCase(dbUser, nil, nil)
			if c.before != nil {
				c.before(dbUser)
			}
			err := uc.ChangePassword(context.Background(), id, password)
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Error:%v", err)
			}
		})
		if !ok {
			break
		}
	}
}

func TestDelete(t *testing.T) {
	var (
		id = uint32(1)
	)
	cases := []struct {
		name    string
		isError bool
		before  func(*users_test.MockUserDB)
	}{
		{
			name:    "DB error. Another error",
			isError: true,
			before: func(db *users_test.MockUserDB) {
				db.On("DeleteUser", mock.Anything, id).Return(errors.New("error"))
			},
		},
		{
			name:    "Good test",
			isError: false,
			before: func(db *users_test.MockUserDB) {
				db.On("DeleteUser", mock.Anything, id).Return(nil)
			},
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			dbUser := users_test.NewMockUserDB(t)
			uc := users.NewUserUseCase(dbUser, nil, nil)
			if c.before != nil {
				c.before(dbUser)
			}
			err := uc.Delete(context.Background(), id)
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Error:%v", err)
			}
		})
		if !ok {
			break
		}
	}
}

func TestGetImage(t *testing.T) {
	var (
		nameImage = "name.png"
		data      = []byte("gdgfd")
	)
	cases := []struct {
		name    string
		isError bool
		before  func(*users_test.MockUserFS)
		want    []byte
	}{
		{
			name:    "FS error",
			isError: true,
			before: func(fs *users_test.MockUserFS) {
				fs.On("GetObject", mock.Anything, nameImage).Return(nil, errors.New("error"))
			},
		},
		{
			name:    "Good test",
			isError: false,
			before: func(fs *users_test.MockUserFS) {
				fs.On("GetObject", mock.Anything, nameImage).Return(data, nil)
			},
			want: data,
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			fs := users_test.NewMockUserFS(t)
			uc := users.NewUserUseCase(nil, fs, nil)
			if c.before != nil {
				c.before(fs)
			}
			got, err := uc.GetImage(context.Background(), nameImage)
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Error:%v", err)
			}
			if !assert.Equal(t, got, c.want) {
				t.Fatalf("Want: %v\nGot: %v", c.want, got)
			}
		})
		if !ok {
			break
		}
	}
}

func TestChangeAvatar(t *testing.T) {
	var (
		id   = uint32(1)
		idDB = "1"
	)
	cases := []struct {
		name    string
		isError bool
		before  func(*users_test.MockUserDB, *users_test.MockUserFS)
	}{
		{
			name:    "FS error",
			isError: true,
			before: func(db *users_test.MockUserDB, fs *users_test.MockUserFS) {
				fs.On("PutObject", mock.Anything, mock.AnythingOfType("string"), mock.Anything, idDB).Return(errors.New("error"))
			},
		},
		{
			name:    "DB error",
			isError: true,
			before: func(db *users_test.MockUserDB, fs *users_test.MockUserFS) {
				fs.On("PutObject", mock.Anything, mock.AnythingOfType("string"), mock.Anything, idDB).Return(nil)
				db.On("ChangeImage", mock.Anything, id, mock.AnythingOfType("string")).Return(errors.New("error"))
			},
		},
		{
			name:    "Good test",
			isError: false,
			before: func(db *users_test.MockUserDB, fs *users_test.MockUserFS) {
				fs.On("PutObject", mock.Anything, mock.AnythingOfType("string"), mock.Anything, idDB).Return(nil)
				db.On("ChangeImage", mock.Anything, id, mock.AnythingOfType("string")).Return(nil)
			},
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			dbUser := users_test.NewMockUserDB(t)
			fs := users_test.NewMockUserFS(t)
			uc := users.NewUserUseCase(dbUser, fs, nil)
			if c.before != nil {
				c.before(dbUser, fs)
			}
			got, err := uc.ChangeAvatar(context.Background(), id, bytes.NewReader([]byte("")))
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Error:%v", err)
			}
			if !strings.HasSuffix(got, ".jpg") || len(got) < 36 {
				t.Fatalf("Bad result: %v", got)
			}
		})
		if !ok {
			break
		}
	}
}

func TestSearch(t *testing.T) {
	var (
		user = &users.User{
			Username: "Gena",
			Email:    "test@",
			Image:    "Ava",
			Id:       "1",
		}
	)
	cases := []struct {
		name    string
		isError bool
		before  func(*users_test.MockUserDB)
		want    *users.User
	}{
		{
			name:    "DB error. Not exist user",
			isError: true,
			before: func(db *users_test.MockUserDB) {
				db.On("GetUserByUsername", mock.Anything, user.Username).Return(nil, users.ErrNotExistUser)
			},
		},
		{
			name:    "DB error. Another error",
			isError: true,
			before: func(db *users_test.MockUserDB) {
				db.On("GetUserByUsername", mock.Anything, user.Username).Return(nil, errors.New("error"))
			},
		},
		{
			name:    "Good test",
			isError: false,
			before: func(db *users_test.MockUserDB) {
				db.On("GetUserByUsername", mock.Anything, user.Username).Return(user, nil)
			},
			want: user,
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			dbUser := users_test.NewMockUserDB(t)
			uc := users.NewUserUseCase(dbUser, nil, nil)
			if c.before != nil {
				c.before(dbUser)
			}
			got, err := uc.Search(context.Background(), user.Username)
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Error:%v", err)
			}
			if got != c.want {
				t.Fatalf("Want: %v\nGot: %v", c.want, got)
			}
		})
		if !ok {
			break
		}
	}
}
