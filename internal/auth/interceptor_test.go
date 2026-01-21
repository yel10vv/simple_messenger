//go:build unit

package auth_test

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"gitlab.com/Linkimania/Me/internal/auth"
)

func TestGetIdFromContext(t *testing.T) {
	value := "12"
	cases := []struct {
		name    string
		value   string
		key     auth.Key
		isError bool
		want    uint32
		job     bool
	}{
		{
			name:    "Not ID",
			isError: true,
			job:     false,
		},
		{
			name:    "Id is not number",
			isError: true,
			job:     true,
			key:     auth.AuthUserId,
			value:   "qw",
		},
		{
			name:    "Good test",
			isError: false,
			job:     true,
			key:     auth.AuthUserId,
			value:   value,
			want:    12,
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "http://example.com/foo", nil)
			if c.job {
				ctx := context.WithValue(r.Context(), c.key, c.value)
				r = r.WithContext(ctx)
			}
			res, err := auth.GetIdFromContext(r)
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Exist error: %v", err)
			}
			if res != c.want {
				t.Fatalf("Want: %v\nGot: %v\n", c.want, res)
			}
		})
		if !ok {
			break
		}
	}
}

func TestCheckExistUser(t *testing.T) {
	var (
		idUser = uint32(1)
	)
	cases := []struct {
		name    string
		job     func(mock sqlmock.Sqlmock)
		isError bool
	}{
		{
			name: "DB error",
			job: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT id FROM users").WillReturnError(sql.ErrConnDone)
			},
			isError: true,
		},
		{
			name: "Ok",
			job: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id"}).AddRow(idUser)
				mock.ExpectQuery("SELECT id FROM users").WillReturnRows(rows)
			},
			isError: false,
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("failed to open sqlmock database: %v", err)
			}
			defer func() {
				_ = db.Close()
			}()
			c.job(mock)
			err = auth.CheckExistUser(context.Background(), db, idUser)
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Exist chat: %v", err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("there were unfulfilled expections: %s", err)
			}
		})
		if !ok {
			break
		}
	}
}

func TestInterceptorMiddleware(t *testing.T) {
	idUser := int64(1)
	idS := "1"
	cases := []struct {
		name     string
		path     string
		method   string
		wantCode int
		key      auth.Key
		value    string
		job      func(mock sqlmock.Sqlmock)
	}{
		{
			name:     "ACL",
			path:     "/sign",
			method:   http.MethodGet,
			wantCode: http.StatusOK,
		},
		{
			name:     "No ACL. Bad ID",
			path:     "/profile",
			method:   http.MethodGet,
			wantCode: http.StatusUnauthorized,
			key:      auth.AuthUserId,
			value:    "qw",
		},
		{
			name:     "No ACL. DB error",
			path:     "/profile",
			method:   http.MethodGet,
			wantCode: http.StatusUnauthorized,
			key:      auth.AuthUserId,
			value:    idS,
			job: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT id FROM users").WillReturnError(sql.ErrConnDone)
			},
		},
		{
			name:     "No ACL. User not exist",
			path:     "/profile",
			method:   http.MethodGet,
			wantCode: http.StatusFound,
			key:      auth.AuthUserId,
			value:    idS,
			job: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT id FROM users").WillReturnError(sql.ErrNoRows)
			},
		},
		{
			name:     "No ACL. Good",
			path:     "/profile",
			method:   http.MethodGet,
			wantCode: http.StatusOK,
			key:      auth.AuthUserId,
			value:    idS,
			job: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id"}).AddRow(idUser)
				mock.ExpectQuery("SELECT id FROM users").WillReturnRows(rows)
			},
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatalf("failed to open sqlmock database: %v", err)
			}
			defer func() {
				_ = db.Close()
			}()
			if c.job != nil {
				c.job(mock)
			}

			mux := http.NewServeMux()
			mux.HandleFunc(c.path, tmpH)
			interMux := auth.InterceptorMiddleware(mux, db)
			ser := httptest.NewServer(interMux)
			req := httptest.NewRequest(c.method, fmt.Sprintf("%s%s", ser.URL, c.path), nil)
			ctx := context.WithValue(req.Context(), c.key, c.value)
			req = req.WithContext(ctx)
			w := httptest.NewRecorder()
			interMux.ServeHTTP(w, req)
			if w.Code != c.wantCode {
				t.Fatalf("bad status code, want: %v, have:%v", c.wantCode, w.Code)
			}
		})
		if !ok {
			break
		}
	}
}
