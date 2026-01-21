//go:build unit

package users_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/d4l3k/messagediff"
	"github.com/stretchr/testify/mock"
	"gitlab.com/Linkimania/Me/internal/auth"
	users_test "gitlab.com/Linkimania/Me/internal/mocks/users"

	"gitlab.com/Linkimania/Me/internal/users"
)

func TestPostRegistration(t *testing.T) {
	var (
		username  = "Gena"
		email     = "Gena@p.ru"
		password  = "Qwerty!23"
		userInput = &users.NewUserInput{
			Username: "Gena",
			Email:    "Gena@p.ru",
			Password: "Qwerty!23",
		}
		sessVal = "token"
	)
	cases := []struct {
		name    string
		isError bool
		code    int
		data    string
		before  func(uc *users_test.MockUserUC)
	}{
		{
			name:    "JSON Error",
			isError: true,
			code:    http.StatusUnprocessableEntity,
		},
		{
			name:    "Invalid body. Not Username",
			isError: true,
			code:    http.StatusBadRequest,
			data:    fmt.Sprintf(`{"email":"%v","password":"%v"}`, email, password),
		},
		{
			name:    "Invalid body. Not Email",
			isError: true,
			code:    http.StatusBadRequest,
			data:    fmt.Sprintf(`{"username":"%v","password":"%v"}`, username, password),
		},
		{
			name:    "Invalid body. Not Password",
			isError: true,
			code:    http.StatusBadRequest,
			data:    fmt.Sprintf(`{"username":"%v","email":"%v"}`, username, email),
		},
		{
			name:    "Invalid body. Bad Username1",
			isError: true,
			code:    http.StatusBadRequest,
			data:    fmt.Sprintf(`{"username":"%v","email":"%v","password":"%v"}`, "12", email, password),
		},
		{
			name:    "Invalid body. Bad Username2",
			isError: true,
			code:    http.StatusBadRequest,
			data:    fmt.Sprintf(`{"username":"%v","email":"%v","password":"%v"}`, "asdfghjklbqwertyu", email, password),
		},
		{
			name:    "Invalid body. Bad Username3",
			isError: true,
			code:    http.StatusBadRequest,
			data:    fmt.Sprintf(`{"username":"%v","email":"%v","password":"%v"}`, "dsfds3;", email, password),
		},
		{
			name:    "Invalid body. Bad email",
			isError: true,
			code:    http.StatusBadRequest,
			data:    fmt.Sprintf(`{"username":"%v","email":"%v","password":"%v"}`, username, "email", password),
		},
		{
			name:    "Invalid body. Bad password1",
			isError: true,
			code:    http.StatusBadRequest,
			data:    fmt.Sprintf(`{"username":"%v","email":"%v","password":"%v"}`, username, email, "password"),
		},
		{
			name:    "Invalid body. Bad password2",
			isError: true,
			code:    http.StatusBadRequest,
			data:    fmt.Sprintf(`{"username":"%v","email":"%v","password":"%v"}`, username, email, "password1233"),
		},
		{
			name:    "Invalid body. Bad password3",
			isError: true,
			code:    http.StatusBadRequest,
			data:    fmt.Sprintf(`{"username":"%v","email":"%v","password":"%v"}`, username, email, "Qr4343b assword"),
		},
		{
			name:    "UceCase error. Exist User",
			isError: true,
			code:    http.StatusConflict,
			data:    fmt.Sprintf(`{"username":"%v","email":"%v","password":"%v"}`, username, email, password),
			before: func(uc *users_test.MockUserUC) {
				uc.On("CreateUser", mock.Anything, userInput).Return("", users.ErrExistUser)
			},
		},
		{
			name:    "UceCase error. Exist Email",
			isError: true,
			code:    http.StatusConflict,
			data:    fmt.Sprintf(`{"username":"%v","email":"%v","password":"%v"}`, username, email, password),
			before: func(uc *users_test.MockUserUC) {
				uc.On("CreateUser", mock.Anything, userInput).Return("", users.ErrExistEmail)
			},
		},
		{
			name:    "UceCase error. Another Error",
			isError: true,
			code:    http.StatusUnprocessableEntity,
			data:    fmt.Sprintf(`{"username":"%v","email":"%v","password":"%v"}`, username, email, password),
			before: func(uc *users_test.MockUserUC) {
				uc.On("CreateUser", mock.Anything, userInput).Return("", errors.New("erorr"))
			},
		},
		{
			name:    "Good Test",
			isError: false,
			code:    http.StatusOK,
			data:    fmt.Sprintf(`{"username":"%v","email":"%v","password":"%v"}`, username, email, password),
			before: func(uc *users_test.MockUserUC) {
				uc.On("CreateUser", mock.Anything, userInput).Return(sessVal, nil)
			},
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			uc := users_test.NewMockUserUC(t)
			uh := users.NewUserHanlder(uc, nil)
			req := httptest.NewRequest("POST", "/registration", bytes.NewReader([]byte(c.data)))
			w := httptest.NewRecorder()
			if c.before != nil {
				c.before(uc)
			}
			uh.PostRegistration(w, req)
			if w.Code != c.code {
				t.Fatalf("Wrong code.\nWant: %v.\nHave: %v", c.code, w.Code)
			}
			if c.isError {
				return
			}
			resp := w.Result()
			coockie_ses := resp.Cookies()
			var needCoockie *http.Cookie = nil
			for _, c := range coockie_ses {
				if c.Name == "session" {
					needCoockie = c
					break
				}
			}
			if needCoockie == nil {
				t.Fatalf("Not coockie")
			}
			value := needCoockie.Value
			if value != sessVal {
				t.Fatalf("Want: %v\nGot: %v", sessVal, value)
			}

		})
		if !ok {
			break
		}
	}
}

func TestPostSign(t *testing.T) {
	var (
		sessVal   = "token"
		userInput = &users.SignUserInput{
			Username: "Gena",
			Password: "q",
		}
	)
	cases := []struct {
		name    string
		isError bool
		code    int
		data    string
		before  func(*users_test.MockUserUC)
	}{
		{
			name:    "JSON Error",
			isError: true,
			code:    http.StatusUnprocessableEntity,
		},
		{
			name:    "UceCase error. Not Exist User",
			isError: true,
			code:    http.StatusUnauthorized,
			data:    fmt.Sprintf(`{"username":"%v", "password":"%v"}`, userInput.Username, userInput.Password),
			before: func(uc *users_test.MockUserUC) {
				uc.On("Login", mock.Anything, userInput).Return("", users.ErrNotExistUser)
			},
		},
		{
			name:    "UceCase error. Pass Invalid",
			isError: true,
			code:    http.StatusUnauthorized,
			data:    fmt.Sprintf(`{"username":"%v", "password":"%v"}`, userInput.Username, userInput.Password),
			before: func(uc *users_test.MockUserUC) {
				uc.On("Login", mock.Anything, userInput).Return("", users.ErrPassInvalid)
			},
		},
		{
			name:    "UceCase error. Pass Invalid",
			isError: true,
			code:    http.StatusUnprocessableEntity,
			data:    fmt.Sprintf(`{"username":"%v", "password":"%v"}`, userInput.Username, userInput.Password),
			before: func(uc *users_test.MockUserUC) {
				uc.On("Login", mock.Anything, userInput).Return("", errors.New("error"))
			},
		},
		{
			name:    "Good test",
			isError: false,
			code:    http.StatusOK,
			data:    fmt.Sprintf(`{"username":"%v", "password":"%v"}`, userInput.Username, userInput.Password),
			before: func(uc *users_test.MockUserUC) {
				uc.On("Login", mock.Anything, userInput).Return(sessVal, nil)
			},
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			uc := users_test.NewMockUserUC(t)
			uh := users.NewUserHanlder(uc, nil)
			req := httptest.NewRequest("POST", "/sign", bytes.NewReader([]byte(c.data)))
			w := httptest.NewRecorder()
			if c.before != nil {
				c.before(uc)
			}
			uh.PostSign(w, req)
			if w.Code != c.code {
				t.Fatalf("Wrong code.\nWant: %v.\nHave: %v", c.code, w.Code)
			}
			if c.isError {
				return
			}
			resp := w.Result()
			coockie_ses := resp.Cookies()
			var needCoockie *http.Cookie = nil
			for _, c := range coockie_ses {
				if c.Name == "session" {
					needCoockie = c
					break
				}
			}
			if needCoockie == nil {
				t.Fatalf("Not coockie")
			}
			value := needCoockie.Value
			if value != sessVal {
				t.Fatalf("Want: %v\nGot: %v", sessVal, value)
			}
		})
		if !ok {
			break
		}
	}
}

func TestLogout(t *testing.T) {
	w := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/logout", nil)
	uh := users.NewUserHanlder(nil, nil)
	uh.Logout(w, req)
	if w.Code != http.StatusFound {
		t.Fatalf("Wrong code.\nWant: %v.\nHave: %v", http.StatusOK, w.Code)
	}
}

func TestGetOwnProfile(t *testing.T) {
	var (
		idU  = uint32(1)
		id   = "1"
		user = &users.User{
			Username: "Gena",
			Email:    "test@",
			Image:    "ava.png",
		}
	)
	cases := []struct {
		name    string
		isError bool
		code    int
		key     auth.Key
		value   string
		before  func(*users_test.MockUserUC, *users_test.MockUserTS, *httptest.ResponseRecorder)
	}{
		{
			name:    "UC Error. Not User",
			value:   id,
			isError: true,
			code:    http.StatusFound,
			key:     auth.AuthUserId,
			before: func(mud *users_test.MockUserUC, ts *users_test.MockUserTS, w *httptest.ResponseRecorder) {
				mud.On("Profile", mock.Anything, idU).Return(nil, users.ErrNotExistUser)
			},
		},
		{
			name:    "UC Error. Another",
			value:   id,
			isError: true,
			code:    http.StatusInternalServerError,
			key:     auth.AuthUserId,
			before: func(mud *users_test.MockUserUC, ts *users_test.MockUserTS, w *httptest.ResponseRecorder) {
				mud.On("Profile", mock.Anything, idU).Return(nil, errors.New("error"))
			},
		},
		{
			name:    "Good test",
			value:   id,
			isError: false,
			code:    http.StatusOK,
			key:     auth.AuthUserId,
			before: func(mud *users_test.MockUserUC, ts *users_test.MockUserTS, w *httptest.ResponseRecorder) {
				mud.On("Profile", mock.Anything, idU).Return(user, nil)
				data := map[string]any{
					"Username": user.Username,
					"Email":    user.Email,
					"Avatar":   "/api/image/" + user.Image,
				}
				ts.On("Render", mock.Anything, w, "myProfile.html", data)
			},
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			uc := users_test.NewMockUserUC(t)
			templetSt := users_test.NewMockUserTS(t)
			uh := users.NewUserHanlder(uc, templetSt)
			ctx := context.WithValue(context.Background(), c.key, c.value)
			req := httptest.NewRequest("GET", "/profile", nil)
			req = req.WithContext(ctx)
			w := httptest.NewRecorder()
			if c.before != nil {
				c.before(uc, templetSt, w)
			}
			uh.GetOwnProfile(w, req)
			if w.Code != c.code {
				t.Fatalf("Wrong code.\nWant: %v.\nHave: %v", c.code, w.Code)
			}
		})
		if !ok {
			break
		}
	}
}

func TestPutProfileUsername(t *testing.T) {
	var (
		username = "Gena"
		id       = "1"
		idU      = uint32(1)
		user     = &users.User{
			Username: "Gena",
		}
	)
	cases := []struct {
		name   string
		code   int
		key    auth.Key
		value  string
		before func(*users_test.MockUserUC)
		data   string
		want   *users.UserResp
	}{
		{
			name:  "JSON Error.",
			code:  http.StatusUnprocessableEntity,
			key:   auth.AuthUserId,
			value: id,
			data:  fmt.Sprintf(`{username":"%v"}`, username),
		},
		{
			name:  "Validate Error.",
			code:  http.StatusBadRequest,
			key:   auth.AuthUserId,
			value: id,
			data:  fmt.Sprintf(`{"username":"%v"}`, "12"),
		},
		{
			name:  "UseCase error. User Exist",
			code:  http.StatusConflict,
			key:   auth.AuthUserId,
			value: id,
			data:  fmt.Sprintf(`{"username":"%v"}`, username),
			before: func(muu *users_test.MockUserUC) {
				muu.On("ChangeUsername", mock.Anything, idU, username).Return(nil, users.ErrExistUser)
			},
		},
		{
			name:  "UseCase error. Another error",
			code:  http.StatusUnprocessableEntity,
			key:   auth.AuthUserId,
			value: id,
			data:  fmt.Sprintf(`{"username":"%v"}`, username),
			before: func(muu *users_test.MockUserUC) {
				muu.On("ChangeUsername", mock.Anything, idU, username).Return(nil, errors.New("error"))
			},
		},
		{
			name:  "Good test",
			code:  http.StatusOK,
			key:   auth.AuthUserId,
			value: id,
			data:  fmt.Sprintf(`{"username":"%v"}`, username),
			before: func(muu *users_test.MockUserUC) {
				muu.On("ChangeUsername", mock.Anything, idU, username).Return(user, nil)
			},
			want: &users.UserResp{
				User: &users.UserProfileResp{
					Username: username,
				},
			},
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			uc := users_test.NewMockUserUC(t)
			uh := users.NewUserHanlder(uc, nil)
			ctx := context.WithValue(context.Background(), c.key, c.value)
			req := httptest.NewRequest("PUT", "/api/profile/username", bytes.NewBuffer([]byte(c.data)))
			req = req.WithContext(ctx)
			w := httptest.NewRecorder()
			if c.before != nil {
				c.before(uc)
			}
			uh.PutProfileUsername(w, req)
			if w.Code != c.code {
				t.Fatalf("Wrong code.\nWant: %v.\nHave: %v", c.code, w.Code)
			}
			if c.want != nil {
				respBody, err := io.ReadAll(w.Body)
				if err != nil {
					t.Fatalf("request error: %v", err)
				}
				got := &users.UserResp{}
				got.User = &users.UserProfileResp{}
				err = json.Unmarshal(respBody, &got)
				if err != nil {
					t.Fatalf("cant unmarshal resp: %s, body: %s", err, respBody)
				}
				diff, equal := messagediff.PrettyDiff(c.want, got)
				if !equal {
					t.Fatalf("\033[1;31mresults not match\033[0m\n \033[1;35mbody\033[0m: %s\n\033[1;32mwant\033[0m %#v\n\033[1;34mgot\033[0m %#v\n\033[1;33mdiff\033[0m:\n%s", respBody, c.want, got, diff)
				}
			}
		})
		if !ok {
			break
		}
	}
}

func TestPutProfileEmail(t *testing.T) {
	var (
		id   = "1"
		idU  = uint32(1)
		user = &users.User{
			Email: "test@m.ru",
		}
	)
	cases := []struct {
		name   string
		code   int
		key    auth.Key
		value  string
		before func(*users_test.MockUserUC)
		data   string
		want   *users.UserResp
	}{
		{
			name:  "JSON Error.",
			code:  http.StatusUnprocessableEntity,
			key:   auth.AuthUserId,
			value: id,
			data:  fmt.Sprintf(`{email":"%v"}`, user.Email),
		},
		{
			name:  "Validate Error.",
			code:  http.StatusBadRequest,
			key:   auth.AuthUserId,
			value: id,
			data:  fmt.Sprintf(`{"email":"%v"}`, "12"),
		},
		{
			name:  "UseCase error. Email Exist",
			code:  http.StatusConflict,
			key:   auth.AuthUserId,
			value: id,
			data:  fmt.Sprintf(`{"email":"%v"}`, user.Email),
			before: func(muu *users_test.MockUserUC) {
				muu.On("ChangeEmail", mock.Anything, idU, user.Email).Return(nil, users.ErrExistEmail)
			},
		},
		{
			name:  "UseCase error. Another error",
			code:  http.StatusUnprocessableEntity,
			key:   auth.AuthUserId,
			value: id,
			data:  fmt.Sprintf(`{"email":"%v"}`, user.Email),
			before: func(muu *users_test.MockUserUC) {
				muu.On("ChangeEmail", mock.Anything, idU, user.Email).Return(nil, errors.New("error"))
			},
		},
		{
			name:  "Good test",
			code:  http.StatusOK,
			key:   auth.AuthUserId,
			value: id,
			data:  fmt.Sprintf(`{"email":"%v"}`, user.Email),
			before: func(muu *users_test.MockUserUC) {
				muu.On("ChangeEmail", mock.Anything, idU, user.Email).Return(user, nil)
			},
			want: &users.UserResp{
				User: &users.UserProfileResp{
					Email: user.Email,
				},
			},
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			uc := users_test.NewMockUserUC(t)
			uh := users.NewUserHanlder(uc, nil)
			ctx := context.WithValue(context.Background(), c.key, c.value)
			req := httptest.NewRequest("PUT", "/api/profile/email", bytes.NewBuffer([]byte(c.data)))
			req = req.WithContext(ctx)
			w := httptest.NewRecorder()
			if c.before != nil {
				c.before(uc)
			}
			uh.PutProfileEmail(w, req)
			if w.Code != c.code {
				t.Fatalf("Wrong code.\nWant: %v.\nHave: %v", c.code, w.Code)
			}
			if c.want != nil {
				respBody, err := io.ReadAll(w.Body)
				if err != nil {
					t.Fatalf("request error: %v", err)
				}
				got := &users.UserResp{}
				got.User = &users.UserProfileResp{}
				err = json.Unmarshal(respBody, &got)
				if err != nil {
					t.Fatalf("cant unmarshal resp: %s, body: %s", err, respBody)
				}
				diff, equal := messagediff.PrettyDiff(c.want, got)
				if !equal {
					t.Fatalf("\033[1;31mresults not match\033[0m\n \033[1;35mbody\033[0m: %s\n\033[1;32mwant\033[0m %#v\n\033[1;34mgot\033[0m %#v\n\033[1;33mdiff\033[0m:\n%s", respBody, c.want, got, diff)
				}
			}
		})
		if !ok {
			break
		}
	}
}

func TestPutProfilePassword(t *testing.T) {
	var (
		id       = "1"
		idU      = uint32(1)
		password = "Qwerty!23"
	)
	cases := []struct {
		name   string
		code   int
		key    auth.Key
		value  string
		before func(*users_test.MockUserUC)
		data   string
	}{
		{
			name:  "JSON Error.",
			code:  http.StatusUnprocessableEntity,
			key:   auth.AuthUserId,
			value: id,
			data:  fmt.Sprintf(`{password:"%v"}`, "1"),
		},
		{
			name:  "Validate Error.",
			code:  http.StatusBadRequest,
			key:   auth.AuthUserId,
			value: id,
			data:  fmt.Sprintf(`{"password":"%v"}`, "12"),
		},
		{
			name:  "Validate Error2.",
			code:  http.StatusBadRequest,
			key:   auth.AuthUserId,
			value: id,
			data:  fmt.Sprintf(`{"password":"%v"}`, "12345678"),
		},
		{
			name:  "UseCase error. Another error",
			code:  http.StatusUnprocessableEntity,
			key:   auth.AuthUserId,
			value: id,
			data:  fmt.Sprintf(`{"password":"%v"}`, password),
			before: func(muu *users_test.MockUserUC) {
				muu.On("ChangePassword", mock.Anything, idU, password).Return(errors.New("error"))
			},
		},
		{
			name:  "Good test",
			code:  http.StatusOK,
			key:   auth.AuthUserId,
			value: id,
			data:  fmt.Sprintf(`{"password":"%v"}`, password),
			before: func(muu *users_test.MockUserUC) {
				muu.On("ChangePassword", mock.Anything, idU, password).Return(nil)
			},
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			uc := users_test.NewMockUserUC(t)
			uh := users.NewUserHanlder(uc, nil)
			ctx := context.WithValue(context.Background(), c.key, c.value)
			req := httptest.NewRequest("PUT", "/api/profile/password", bytes.NewBuffer([]byte(c.data)))
			req = req.WithContext(ctx)
			w := httptest.NewRecorder()
			if c.before != nil {
				c.before(uc)
			}
			uh.PutProfilePassword(w, req)
			if w.Code != c.code {
				t.Fatalf("Wrong code.\nWant: %v.\nHave: %v", c.code, w.Code)
			}
		})
		if !ok {
			break
		}
	}
}

func TestDeleteProfile(t *testing.T) {
	var (
		id  = "1"
		idU = uint32(1)
	)
	cases := []struct {
		name    string
		isError bool
		code    int
		key     auth.Key
		value   string
		before  func(*users_test.MockUserUC)
	}{
		{
			name:    "UseCase error",
			key:     auth.AuthUserId,
			value:   id,
			isError: true,
			code:    http.StatusUnprocessableEntity,
			before: func(mud *users_test.MockUserUC) {
				mud.On("Delete", mock.Anything, idU).Return(errors.New("error"))
			},
		},
		{
			name:    "Good test",
			key:     auth.AuthUserId,
			value:   id,
			isError: true,
			code:    http.StatusOK,
			before: func(mud *users_test.MockUserUC) {
				mud.On("Delete", mock.Anything, idU).Return(nil)
			},
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			uc := users_test.NewMockUserUC(t)
			uh := users.NewUserHanlder(uc, nil)
			ctx := context.WithValue(context.Background(), c.key, c.value)
			req := httptest.NewRequest("DELETE", "/profile", nil)
			req = req.WithContext(ctx)
			w := httptest.NewRecorder()
			if c.before != nil {
				c.before(uc)
			}
			uh.DeleteProfile(w, req)
			if w.Code != c.code {
				t.Fatalf("Wrong code.\nWant: %v.\nHave: %v", c.code, w.Code)
			}
		})
		if !ok {
			break
		}
	}
}

func TestGetImageHandler(t *testing.T) {
	var (
		path      = "/api/image/avatar.jpg"
		imageName = "avatar.jpg"
	)
	cases := []struct {
		name   string
		code   int
		before func(*users_test.MockUserUC)
		path   string
	}{
		{
			name: "Path Error.",
			code: http.StatusNotFound,
		},
		{
			name: "UceCase Error.",
			path: imageName,
			code: http.StatusUnprocessableEntity,
			before: func(mud *users_test.MockUserUC) {
				mud.On("GetImage", mock.Anything, imageName).Return(nil, errors.New("FS error"))
			},
		},
		{
			name: "Good test.",
			path: imageName,
			code: http.StatusOK,
			before: func(mud *users_test.MockUserUC) {
				mud.On("GetImage", mock.Anything, imageName).Return([]byte{34}, nil)
			},
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			uc := users_test.NewMockUserUC(t)
			uh := users.NewUserHanlder(uc, nil)
			req := httptest.NewRequest("GET", path, nil)
			req.SetPathValue("imageName", c.path)
			w := httptest.NewRecorder()
			if c.before != nil {
				c.before(uc)
			}
			uh.GetImage(w, req)
			if w.Code != c.code {
				t.Fatalf("Wrong code.\nWant: %v.\nHave: %v", c.code, w.Code)
			}
		})
		if !ok {
			break
		}
	}
}

func TestPutImage(t *testing.T) {
	var (
		id        = "1"
		idU       = uint32(1)
		nameImage = "Gena.jpg"
	)
	f, err := os.CreateTemp("", "example")
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		_ = os.Remove(f.Name()) // clean up
	}()
	cases := []struct {
		name      string
		code      int
		key       auth.Key
		value     string
		formValue string
		before    func(*users_test.MockUserUC)
		want      *users.UserResp
	}{
		{
			name:  "Change image Error. Not File error",
			code:  http.StatusUnprocessableEntity,
			key:   auth.AuthUserId,
			value: id,
		},
		{
			name:      "UceCase error",
			formValue: "image",
			code:      http.StatusUnprocessableEntity,
			key:       auth.AuthUserId,
			value:     id,
			before: func(mud *users_test.MockUserUC) {
				mud.On("ChangeAvatar", mock.Anything, idU, mock.Anything).Return("", errors.New("error"))
			},
		},
		{
			name:      "Good test",
			formValue: "image",
			code:      http.StatusOK,
			key:       auth.AuthUserId,
			value:     id,
			before: func(mud *users_test.MockUserUC) {
				mud.On("ChangeAvatar", mock.Anything, idU, mock.Anything).Return(nameImage, nil)
			},
			want: &users.UserResp{
				User: &users.UserProfileResp{
					Image: "/api/image/" + nameImage,
				},
			},
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			var buf bytes.Buffer
			writer := multipart.NewWriter(&buf)
			part, err := writer.CreateFormFile(c.formValue, f.Name())
			if err != nil {
				t.Fatal(err)
			}
			if _, err := io.Copy(part, f); err != nil {
				t.Fatal(err)
			}

			uc := users_test.NewMockUserUC(t)
			uh := users.NewUserHanlder(uc, nil)
			ctx := context.WithValue(context.Background(), c.key, c.value)
			req := httptest.NewRequest("POST", "/api/image", &buf)
			req = req.WithContext(ctx)
			req.Header.Set("Content-Type", writer.FormDataContentType())
			_ = writer.Close()
			w := httptest.NewRecorder()
			if c.before != nil {
				c.before(uc)
			}
			uh.PutImage(w, req)
			if w.Code != c.code {
				t.Fatalf("Wrong code.\nWant: %v.\nHave: %v", c.code, w.Code)
			}
			if c.want != nil {
				respBody, err := io.ReadAll(w.Body)
				if err != nil {
					t.Fatalf("request error: %v", err)
				}
				got := &users.UserResp{}
				got.User = &users.UserProfileResp{}
				err = json.Unmarshal(respBody, &got)
				if err != nil {
					t.Fatalf("cant unmarshal resp: %s, body: %s", err, respBody)
				}
				diff, equal := messagediff.PrettyDiff(c.want, got)
				if !equal {
					t.Fatalf("\033[1;31mresults not match\033[0m\n \033[1;35mbody\033[0m: %s\n\033[1;32mwant\033[0m %#v\n\033[1;34mgot\033[0m %#v\n\033[1;33mdiff\033[0m:\n%s", respBody, c.want, got, diff)
				}
			}
		})
		if !ok {
			break
		}
	}
}

func TestSearchUser(t *testing.T) {
	var (
		id    = "1"
		idU   = uint32(1)
		user1 = &users.User{
			Username: "Gena1",
			Email:    "Email1",
			Image:    "ava1",
			Id:       "id1",
		}
		user2 = &users.User{
			Username: "Vasya2",
			Email:    "Email2",
			Image:    "ava2",
			Id:       "id2",
		}
	)
	cases := []struct {
		name    string
		isError bool
		code    int
		key     auth.Key
		value   string
		before  func(*users_test.MockUserUC, *users_test.MockUserTS, *httptest.ResponseRecorder)
	}{
		{
			name:    "UceCase Error 1. Error",
			isError: true,
			code:    http.StatusUnprocessableEntity,
			key:     auth.AuthUserId,
			value:   id,
			before: func(mud *users_test.MockUserUC, ts *users_test.MockUserTS, w *httptest.ResponseRecorder) {
				mud.On("Profile", mock.Anything, idU).Return(nil, errors.New("error"))
			},
		},
		{
			name:    "UceCase Error. Not exist User",
			isError: true,
			code:    http.StatusNotFound,
			key:     auth.AuthUserId,
			value:   id,
			before: func(mud *users_test.MockUserUC, ts *users_test.MockUserTS, w *httptest.ResponseRecorder) {
				mud.On("Profile", mock.Anything, idU).Return(user1, nil)
				mud.On("Search", mock.Anything, user2.Username).Return(nil, users.ErrNotExistUser)
				data := map[string]any{
					"Username": user1.Username,
				}
				ts.On("Render", mock.Anything, w, "userProfile404.html", data)
			},
		},
		{
			name:    "UceCase Error. Anotyher error",
			isError: true,
			code:    http.StatusUnprocessableEntity,
			key:     auth.AuthUserId,
			value:   id,
			before: func(mud *users_test.MockUserUC, ts *users_test.MockUserTS, w *httptest.ResponseRecorder) {
				mud.On("Profile", mock.Anything, idU).Return(user1, nil)
				mud.On("Search", mock.Anything, user2.Username).Return(nil, errors.New("error"))
			},
		},
		{
			name:    "Good test",
			isError: false,
			code:    http.StatusOK,
			key:     auth.AuthUserId,
			value:   id,
			before: func(mud *users_test.MockUserUC, ts *users_test.MockUserTS, w *httptest.ResponseRecorder) {
				mud.On("Profile", mock.Anything, idU).Return(user1, nil)
				mud.On("Search", mock.Anything, user2.Username).Return(user2, nil)
				data := map[string]any{
					"Username":       user1.Username,
					"AvatarSearch":   "/api/image/" + user2.Image,
					"UsernameSearch": user2.Username,
					"IDSearch":       user2.Id,
				}
				ts.On("Render", mock.Anything, w, "userProfile.html", data)
			},
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			uc := users_test.NewMockUserUC(t)
			templetSt := users_test.NewMockUserTS(t)
			uh := users.NewUserHanlder(uc, templetSt)
			ctx := context.WithValue(context.Background(), c.key, c.value)
			req := httptest.NewRequest("GET", "/profile/"+user2.Username, nil)
			req = req.WithContext(ctx)
			req.SetPathValue("username", user2.Username)
			w := httptest.NewRecorder()
			if c.before != nil {
				c.before(uc, templetSt, w)
			}
			uh.SearchUser(w, req)
			if w.Code != c.code {
				t.Fatalf("Wrong code.\nWant: %v.\nHave: %v", c.code, w.Code)
			}
		})
		if !ok {
			break
		}
	}
}
