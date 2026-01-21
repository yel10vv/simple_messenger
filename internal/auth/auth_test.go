//go:build unit

package auth_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/mock"
	"gitlab.com/Linkimania/Me/internal/auth"
	users_test "gitlab.com/Linkimania/Me/internal/mocks/users"
)

func TestCheckACL(t *testing.T) {
	cases := []struct {
		name   string
		path   string
		isGood bool
	}{
		{
			name: "Bad test1",
			path: "/gfdgd",
		},
		{
			name: "Bad test2",
			path: "/profile",
		},
		{
			name:   "Good test",
			path:   "/sign",
			isGood: true,
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			res := auth.CheckACL(c.path)
			if res != c.isGood {
				t.Fatalf("Wrona answer")
			}
		})
		if !ok {
			break
		}
	}
}

func TestGetValueFromCoockies(t *testing.T) {
	cases := []struct {
		name  string
		value string
	}{
		{
			name: "Bad test1",
		},
		{
			name:  "Good test",
			value: "session",
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			coockie := &http.Cookie{
				Name:  c.value,
				Value: c.value,
			}
			res := auth.GetValueFromCoockies([]*http.Cookie{coockie})
			if res != c.value {
				t.Fatalf("Wrona answer")
			}
		})
		if !ok {
			break
		}
	}
}

func tmpH(w http.ResponseWriter, r *http.Request) {

}

func TestAuthMiddleware(t *testing.T) {
	client := &http.Client{Timeout: 10 * time.Second}
	id := "!"
	cases := []struct {
		name     string
		path     string
		pathRe   string
		method   string
		wantCode int
		coockie  *http.Cookie
		before   func(token *users_test.MockUserToken, value string)
	}{
		{
			name:     "logout",
			path:     "/logout",
			method:   http.MethodGet,
			wantCode: http.StatusOK,
		},
		{
			name:     "ACL",
			path:     "/sign",
			method:   http.MethodGet,
			wantCode: http.StatusOK,
		},
		{
			name:     "ACL, coockie",
			path:     "/sign",
			method:   http.MethodGet,
			wantCode: http.StatusOK,
			coockie: &http.Cookie{
				Name:  "session",
				Value: id,
			},
			before: func(token *users_test.MockUserToken, value string) {
				token.On("Check", mock.Anything, id).Return("", errors.New("JWT error"))
			},
		},
		{
			name:     "ACL, coockie, auth",
			path:     "/sign",
			pathRe:   "/profile",
			method:   http.MethodGet,
			wantCode: http.StatusOK,
			coockie: &http.Cookie{
				Name:  "session",
				Value: id,
			},
			before: func(token *users_test.MockUserToken, value string) {
				token.On("Check", mock.Anything, id).Return(id, nil)
			},
		},
		{
			name:     "NO ACL",
			path:     "/go",
			pathRe:   "/sign",
			method:   http.MethodGet,
			wantCode: http.StatusOK,
		},
		{
			name:     "NO ACL, coockie",
			path:     "/go",
			pathRe:   "/sign",
			method:   http.MethodGet,
			wantCode: http.StatusOK,
			coockie: &http.Cookie{
				Name:  "session",
				Value: id,
			},
			before: func(token *users_test.MockUserToken, value string) {
				token.On("Check", mock.Anything, id).Return("", errors.New("JWT error"))
			},
		},
		{
			name:     "NO ACL, coockie, auth",
			path:     "/go",
			method:   http.MethodGet,
			wantCode: http.StatusOK,
			coockie: &http.Cookie{
				Name:  "session",
				Value: id,
			},
			before: func(token *users_test.MockUserToken, value string) {
				token.On("Check", mock.Anything, id).Return(id, nil)
			},
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			jwtT := users_test.NewMockUserToken(t)
			if c.before != nil {
				c.before(jwtT, c.coockie.Value)
			}
			mux := http.NewServeMux()
			mux.HandleFunc(c.path, tmpH)
			if c.pathRe != "" {
				mux.HandleFunc(c.pathRe, tmpH)
			}
			authMux := auth.AuthMiddleware(mux, jwtT)
			ser := httptest.NewServer(authMux)
			req, _ := http.NewRequest(c.method, fmt.Sprintf("%s%s", ser.URL, c.path), nil)
			if c.coockie != nil {
				req.AddCookie(c.coockie)
			}
			resp, err := client.Do(req)
			if err != nil {
				t.Fatalf("Request error: %v", err)
				return
			}
			defer func() {
				_ = resp.Body.Close()
			}()
			if resp.StatusCode != c.wantCode {
				t.Fatalf("bad status code, want: %v, have:%v", c.wantCode, resp.StatusCode)
			}
		})
		if !ok {
			break
		}
	}
}
