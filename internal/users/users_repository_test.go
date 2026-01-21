//go:build unit

package users_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"

	users_test "gitlab.com/Linkimania/Me/internal/mocks/users"
	"gitlab.com/Linkimania/Me/internal/users"
)

func TestCheckExistUsername(t *testing.T) {
	var (
		username = "VASYA"
	)
	cases := []struct {
		name     string
		job      func(mock sqlmock.Sqlmock)
		want     error
		username string
	}{
		{
			name:     "Exist User",
			username: username,
			job: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"username"}).AddRow(username)
				mock.ExpectQuery("SELECT username FROM users").WillReturnRows(rows)
			},
			want: users.ErrExistUser,
		},
		{
			name:     "Not exist User",
			username: username,
			job: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT username FROM users").WillReturnError(sql.ErrNoRows)
			},
			want: nil,
		},
		{
			name:     "Error DB",
			username: username,
			job: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT username FROM users").WillReturnError(sql.ErrConnDone)
			},
			want: sql.ErrConnDone,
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
			ur := users.NewUserRepository(db, nil)
			err = ur.CheckExistUsername(context.Background(), db, c.username)
			if !assert.Equal(t, c.want, err) {
				t.Fatalf("Want: %v \n Got: %v\n", c.want, err)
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

func TestCheckExistEmail(t *testing.T) {
	var (
		email = "VASYA@email.com"
	)
	cases := []struct {
		name  string
		job   func(mock sqlmock.Sqlmock)
		want  error
		email string
	}{
		{
			name:  "Exist Email",
			email: email,
			job: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"email"}).AddRow(email)
				mock.ExpectQuery("SELECT email FROM users").WillReturnRows(rows)
			},
			want: users.ErrExistEmail,
		},
		{
			name:  "Not exist email",
			email: email,
			job: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT email FROM users").WillReturnError(sql.ErrNoRows)
			},
			want: nil,
		},
		{
			name:  "Error DB",
			email: email,
			job: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT email FROM users").WillReturnError(sql.ErrConnDone)
			},
			want: sql.ErrConnDone,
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
			ur := users.NewUserRepository(db, nil)
			err = ur.CheckExistEmail(context.Background(), db, c.email)
			if !assert.Equal(t, c.want, err) {
				t.Fatalf("Want: %v \n Got: %v\n", c.want, err)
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

func TestAddNewUser(t *testing.T) {
	var (
		username = "VASYA"
		email    = "VASYA@email.com"
		password = "LIKE123!"
		avatar   = "avatar.png"
		id       = uint32(1)
	)
	cases := []struct {
		name    string
		job     func(mock sqlmock.Sqlmock)
		isError bool
		want    uint32
	}{
		{
			name: "Error DB",
			job: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("INSERT INTO users").WillReturnError(sql.ErrConnDone)
			},
			isError: true,
		},
		{
			name: "Good Test",
			job: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id"}).AddRow(id)
				mock.ExpectQuery("INSERT INTO users").WillReturnRows(rows)
			},
			isError: false,
			want:    id,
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
			ur := users.NewUserRepository(db, nil)
			id, err := ur.AddNewUser(context.Background(), db, username, email, []byte(password), avatar)
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Exist error: %v", err)
			}
			if !assert.Equal(t, c.want, id) {
				t.Fatalf("Want: %v \n Got: %v\n", c.want, err)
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

func TestNewUser(t *testing.T) {
	var (
		username = "VASYA"
		email    = "VASYA@email.com"
		password = "LIKE123!"
		id       = 1
		idS      = "1"
		image    = "avatar.jpg"
	)
	cases := []struct {
		name    string
		job     func(mock sqlmock.Sqlmock)
		want    *users.User
		isError bool
	}{
		{
			name: "Transaction Begin Error",
			job: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin().WillReturnError(sql.ErrConnDone)
			},
			isError: true,
		},
		{
			name: "Exist username",
			job: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				rows := sqlmock.NewRows([]string{"username"}).AddRow(username)
				mock.ExpectQuery("SELECT username FROM users").WillReturnRows(rows)
			},
			isError: true,
		},
		{
			name: "Exist email",
			job: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectQuery("SELECT username FROM users").WillReturnError(sql.ErrNoRows)
				rows := sqlmock.NewRows([]string{"email"}).AddRow(email)
				mock.ExpectQuery("SELECT email FROM users").WillReturnRows(rows)
			},
			isError: true,
		},
		{
			name: "Error in AddUser",
			job: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectQuery("SELECT username FROM users").WillReturnError(sql.ErrNoRows)
				mock.ExpectQuery("SELECT email FROM users").WillReturnError(sql.ErrNoRows)
				mock.ExpectQuery("INSERT INTO users").WillReturnError(sql.ErrConnDone)
			},
			isError: true,
		},
		{
			name: "Error in Commit",
			job: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectQuery("SELECT username FROM users").WillReturnError(sql.ErrNoRows)
				mock.ExpectQuery("SELECT email FROM users").WillReturnError(sql.ErrNoRows)
				rows := sqlmock.NewRows([]string{"id"}).AddRow(id)
				mock.ExpectQuery("INSERT INTO users").WillReturnRows(rows)
				mock.ExpectCommit().WillReturnError(sql.ErrConnDone)
			},
			isError: true,
		},
		{
			name: "Good test",
			job: func(mock sqlmock.Sqlmock) {
				mock.ExpectBegin()
				mock.ExpectQuery("SELECT username FROM users").WillReturnError(sql.ErrNoRows)
				mock.ExpectQuery("SELECT email FROM users").WillReturnError(sql.ErrNoRows)
				rows := sqlmock.NewRows([]string{"id"}).AddRow(id)
				mock.ExpectQuery("INSERT INTO users").WillReturnRows(rows)
				mock.ExpectCommit()
			},
			isError: false,
			want: &users.User{
				Username: username,
				Email:    email,
				Id:       idS,
				Image:    image,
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
			c.job(mock)
			ur := users.NewUserRepository(db, nil)
			user, err := ur.NewUser(context.Background(), username, email, []byte(password))
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Exist error: %v", err)
			}
			if !assert.Equal(t, c.want, user) {
				t.Fatalf("Want: %v \n Got: %v\n", c.want, err)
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

func TestGetUser(t *testing.T) {
	var (
		username = "VASYA"
		email    = "VASYA@email.com"
		id       = uint32(1)
		avatar   = "123.png"
		idDB     = "1"
		user     = &users.User{
			Username: username,
			Email:    email,
			Image:    avatar,
			Id:       idDB,
		}
	)
	cases := []struct {
		name    string
		job     func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB)
		want    *users.User
		isError bool
	}{
		{
			name: "Cash Find User",
			job: func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB) {
				cash.On("GetUserById", context.Background(), id).Return(user, nil)
			},
			isError: false,
			want:    user,
		},
		{
			name: "Not Exist user",
			job: func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB) {
				cash.On("GetUserById", context.Background(), id).Return(nil, errors.New("error"))
				mock.ExpectQuery("SELECT id, email, username, avatar FROM users").WillReturnError(sql.ErrNoRows)
			},
			isError: true,
		},
		{
			name: "DB error",
			job: func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB) {
				cash.On("GetUserById", context.Background(), id).Return(nil, errors.New("error"))
				mock.ExpectQuery("SELECT id, email, username, avatar FROM users").WillReturnError(sql.ErrConnDone)
			},
			isError: true,
		},
		{
			name: "Good test. Cash Bad",
			job: func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB) {
				cash.On("GetUserById", context.Background(), id).Return(nil, errors.New("error"))
				rows := sqlmock.NewRows([]string{"id", "email", "username", "avatar"}).AddRow(id, email, username, avatar)
				mock.ExpectQuery("SELECT id, email, username, avatar FROM users").WillReturnRows(rows)
				cash.On("SetUserById", context.Background(), id, user).Return(errors.New("error"))
			},
			isError: false,
			want:    user,
		},
		{
			name: "Good test. Cash Good",
			job: func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB) {
				cash.On("GetUserById", context.Background(), id).Return(nil, errors.New("error"))
				rows := sqlmock.NewRows([]string{"id", "email", "username", "avatar"}).AddRow(id, email, username, avatar)
				mock.ExpectQuery("SELECT id, email, username, avatar FROM users").WillReturnRows(rows)
				cash.On("SetUserById", context.Background(), id, user).Return(nil)
			},
			isError: false,
			want:    user,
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
			cash := users_test.NewMockCashDB(t)
			ur := users.NewUserRepository(db, cash)
			c.job(mock, cash)
			user, err := ur.GetUser(context.Background(), id)
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Exist error: %v", err)
			}
			if !assert.Equal(t, c.want, user) {
				t.Fatalf("Want: %v \n Got: %v\n", c.want, err)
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

func TestGetUserByUsername(t *testing.T) {
	var (
		username = "VASYA"
		email    = "VASYA@email.com"
		avatar   = "123.png"
		id       = uint32(1)
		idDB     = "1"
	)
	cases := []struct {
		name    string
		job     func(mock sqlmock.Sqlmock)
		want    *users.User
		isError bool
	}{
		{
			name: "Not Exist user",
			job: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT id, email, username, avatar FROM users").WillReturnError(sql.ErrNoRows)
			},
			isError: true,
		},
		{
			name: "DB error",
			job: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT id, email, username, avatar FROM users").WillReturnError(sql.ErrConnDone)
			},
			isError: true,
		},
		{
			name: "Good test",
			job: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id", "email", "username", "avatar"}).AddRow(id, email, username, avatar)
				mock.ExpectQuery("SELECT id, email, username, avatar FROM users").WillReturnRows(rows)
			},
			isError: false,
			want: &users.User{
				Username: username,
				Email:    email,
				Image:    avatar,
				Id:       idDB,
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
			c.job(mock)
			ur := users.NewUserRepository(db, nil)
			user, err := ur.GetUserByUsername(context.Background(), username)
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Exist error: %v", err)
			}
			if !assert.Equal(t, c.want, user) {
				t.Fatalf("Want: %v \n Got: %v\n", c.want, err)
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

func TestLoginUser(t *testing.T) {
	var (
		username = "VASYA"
		password = []byte("q")
		id       = "1"
	)
	cases := []struct {
		name    string
		job     func(mock sqlmock.Sqlmock)
		want    *users.LoginUser
		isError bool
	}{
		{
			name: "Not Exist user",
			job: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT id, password FROM users").WillReturnError(sql.ErrNoRows)
			},
			isError: true,
		},
		{
			name: "DB error",
			job: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT id, password FROM users").WillReturnError(sql.ErrConnDone)
			},
			isError: true,
		},
		{
			name: "Good test",
			job: func(mock sqlmock.Sqlmock) {
				//passwordDB := utility.HashPassword(password, salt)
				rows := sqlmock.NewRows([]string{"id", "password"}).AddRow(id, password)
				mock.ExpectQuery("SELECT id, password FROM users").WillReturnRows(rows)
			},
			isError: false,
			want: &users.LoginUser{
				ID:       id,
				Password: password,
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
			c.job(mock)
			ur := users.NewUserRepository(db, nil)
			user, err := ur.LoginUser(context.Background(), username)
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Exist error: %v", err)
			}
			if !assert.Equal(t, c.want, user) {
				t.Fatalf("Want: %v \n Got: %v\n", c.want, err)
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

func TestDeleteUser(t *testing.T) {
	var (
		id = uint32(1)
	)
	cases := []struct {
		name    string
		job     func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB)
		want    *users.User
		isError bool
	}{
		{
			name: "Cash Bad. DB error",
			job: func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB) {
				cash.On("DelUserByUd", context.Background(), id).Return(errors.New("error"))
				mock.ExpectExec("DELETE FROM users").WillReturnError(sql.ErrConnDone)
			},
			isError: true,
		},
		{
			name: "DB error",
			job: func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB) {
				cash.On("DelUserByUd", context.Background(), id).Return(nil)
				mock.ExpectExec("DELETE FROM users").WillReturnError(sql.ErrConnDone)
			},
			isError: true,
		},
		{
			name: "Good test. Cash Bad2",
			job: func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB) {
				cash.On("DelUserByUd", context.Background(), id).Return(nil)
				mock.ExpectExec("DELETE FROM users").WillReturnResult(sqlmock.NewResult(1, 1))
				cash.On("DelUserByUd", context.Background(), id).Return(errors.New("error"))
			},
			isError: false,
		},
		{
			name: "Good test",
			job: func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB) {
				cash.On("DelUserByUd", context.Background(), id).Return(nil)
				mock.ExpectExec("DELETE FROM users").WillReturnResult(sqlmock.NewResult(1, 1))
				cash.On("DelUserByUd", context.Background(), id).Return(nil)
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
			cash := users_test.NewMockCashDB(t)
			ur := users.NewUserRepository(db, cash)
			c.job(mock, cash)
			err = ur.DeleteUser(context.Background(), id)
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Exist error: %v", err)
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

func TestChangeUsernameDB(t *testing.T) {
	var (
		username = "VASYA"
		email    = "VASYA@email.com"
		avatar   = "123.png"
		id       = uint32(1)
	)
	cases := []struct {
		name    string
		job     func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB)
		want    *users.User
		isError bool
	}{
		{
			name: "Cash error. Transaction Error",
			job: func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB) {
				cash.On("DelUserByUd", context.Background(), id).Return(errors.New("error"))
				mock.ExpectBegin().WillReturnError(sql.ErrConnDone)
			},
			isError: true,
		},
		{
			name: "Transaction Error",
			job: func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB) {
				cash.On("DelUserByUd", context.Background(), id).Return(nil)
				mock.ExpectBegin().WillReturnError(sql.ErrConnDone)
			},
			isError: true,
		},
		{
			name: "Exist user",
			job: func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB) {
				cash.On("DelUserByUd", context.Background(), id).Return(nil)
				mock.ExpectBegin()
				mock.ExpectQuery("SELECT username FROM").WillReturnError(sql.ErrConnDone)
			},
			isError: true,
		},
		{
			name: "Update error",
			job: func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB) {
				cash.On("DelUserByUd", context.Background(), id).Return(nil)
				mock.ExpectBegin()
				mock.ExpectQuery("SELECT username FROM users").WillReturnError(sql.ErrNoRows)
				mock.ExpectQuery("UPDATE users SET username").WillReturnError(sql.ErrConnDone)
			},
			isError: true,
		},
		{
			name: "Commit error",
			job: func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB) {
				cash.On("DelUserByUd", context.Background(), id).Return(nil)
				mock.ExpectBegin()
				mock.ExpectQuery("SELECT username FROM users").WillReturnError(sql.ErrNoRows)
				rows := sqlmock.NewRows([]string{"email", "username", "avatar"}).AddRow(email, username, avatar)
				mock.ExpectQuery("UPDATE users SET username").WillReturnRows(rows)
				mock.ExpectCommit().WillReturnError(sql.ErrConnDone)
			},
			isError: true,
		},
		{
			name: "Good test. Cash error 2",
			job: func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB) {
				cash.On("DelUserByUd", context.Background(), id).Return(nil)
				mock.ExpectBegin()
				mock.ExpectQuery("SELECT username FROM users").WillReturnError(sql.ErrNoRows)
				rows := sqlmock.NewRows([]string{"email", "username", "avatar"}).AddRow(email, username, avatar)
				mock.ExpectQuery("UPDATE users SET username").WillReturnRows(rows)
				mock.ExpectCommit()
				cash.On("DelUserByUd", context.Background(), id).Return(errors.New("error"))
			},
			isError: false,
			want: &users.User{
				Username: username,
				Email:    email,
				Image:    avatar,
			},
		},
		{
			name: "Good test",
			job: func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB) {
				cash.On("DelUserByUd", context.Background(), id).Return(nil)
				mock.ExpectBegin()
				mock.ExpectQuery("SELECT username FROM users").WillReturnError(sql.ErrNoRows)
				rows := sqlmock.NewRows([]string{"email", "username", "avatar"}).AddRow(email, username, avatar)
				mock.ExpectQuery("UPDATE users SET username").WillReturnRows(rows)
				mock.ExpectCommit()
				cash.On("DelUserByUd", context.Background(), id).Return(nil)
			},
			isError: false,
			want: &users.User{
				Username: username,
				Email:    email,
				Image:    avatar,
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
			cash := users_test.NewMockCashDB(t)
			ur := users.NewUserRepository(db, cash)
			c.job(mock, cash)
			user, err := ur.ChangeUsername(context.Background(), id, username)
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Exist error: %v", err)
			}
			if !assert.Equal(t, c.want, user) {
				t.Fatalf("Want: %v \n Got: %v\n", c.want, err)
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

func TestChangeEmailDB(t *testing.T) {
	var (
		username = "VASYA"
		email    = "VASYA@email.com"
		avatar   = "123.png"
		id       = uint32(1)
	)
	cases := []struct {
		name    string
		job     func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB)
		want    *users.User
		isError bool
	}{
		{
			name: "Cash error. Transaction Error",
			job: func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB) {
				cash.On("DelUserByUd", context.Background(), id).Return(errors.New("error"))
				mock.ExpectBegin().WillReturnError(sql.ErrConnDone)
			},
			isError: true,
		},
		{
			name: "Transaction Error",
			job: func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB) {
				cash.On("DelUserByUd", context.Background(), id).Return(nil)
				mock.ExpectBegin().WillReturnError(sql.ErrConnDone)
			},
			isError: true,
		},
		{
			name: "Exist email",
			job: func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB) {
				cash.On("DelUserByUd", context.Background(), id).Return(nil)
				mock.ExpectBegin()
				mock.ExpectQuery("SELECT email FROM").WillReturnError(sql.ErrConnDone)
			},
			isError: true,
		},
		{
			name: "Update error",
			job: func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB) {
				cash.On("DelUserByUd", context.Background(), id).Return(nil)
				mock.ExpectBegin()
				mock.ExpectQuery("SELECT email FROM users").WillReturnError(sql.ErrNoRows)
				mock.ExpectQuery("UPDATE users SET email").WillReturnError(sql.ErrConnDone)
			},
			isError: true,
		},
		{
			name: "Commit error",
			job: func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB) {
				cash.On("DelUserByUd", context.Background(), id).Return(nil)
				mock.ExpectBegin()
				mock.ExpectQuery("SELECT email FROM users").WillReturnError(sql.ErrNoRows)
				rows := sqlmock.NewRows([]string{"email", "username", "avatar"}).AddRow(email, username, avatar)
				mock.ExpectQuery("UPDATE users SET email").WillReturnRows(rows)
				mock.ExpectCommit().WillReturnError(sql.ErrConnDone)
			},
			isError: true,
		},
		{
			name: "Good test. Cash error 2",
			job: func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB) {
				cash.On("DelUserByUd", context.Background(), id).Return(nil)
				mock.ExpectBegin()
				mock.ExpectQuery("SELECT email FROM users").WillReturnError(sql.ErrNoRows)
				rows := sqlmock.NewRows([]string{"email", "username", "avatar"}).AddRow(email, username, avatar)
				mock.ExpectQuery("UPDATE users SET email").WillReturnRows(rows)
				mock.ExpectCommit()
				cash.On("DelUserByUd", context.Background(), id).Return(errors.New("error"))
			},
			isError: false,
			want: &users.User{
				Username: username,
				Email:    email,
				Image:    avatar,
			},
		},
		{
			name: "Good test",
			job: func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB) {
				cash.On("DelUserByUd", context.Background(), id).Return(nil)
				mock.ExpectBegin()
				mock.ExpectQuery("SELECT email FROM users").WillReturnError(sql.ErrNoRows)
				rows := sqlmock.NewRows([]string{"email", "username", "avatar"}).AddRow(email, username, avatar)
				mock.ExpectQuery("UPDATE users SET email").WillReturnRows(rows)
				mock.ExpectCommit()
				cash.On("DelUserByUd", context.Background(), id).Return(nil)
			},
			isError: false,
			want: &users.User{
				Username: username,
				Email:    email,
				Image:    avatar,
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
			cash := users_test.NewMockCashDB(t)
			ur := users.NewUserRepository(db, cash)
			c.job(mock, cash)
			user, err := ur.ChangeEmail(context.Background(), id, email)
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Exist error: %v", err)
			}
			if !assert.Equal(t, c.want, user) {
				t.Fatalf("Want: %v \n Got: %v\n", c.want, err)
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

func TestChangePasswordDB(t *testing.T) {
	var (
		id       = uint32(1)
		password = []byte("q")
	)
	cases := []struct {
		name    string
		job     func(mock sqlmock.Sqlmock)
		isError bool
	}{
		{
			name: "Update error",
			job: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec("UPDATE users SET password").WillReturnError(sql.ErrConnDone)
			},
			isError: true,
		},
		{
			name: "Good test",
			job: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec("UPDATE users SET password").WillReturnResult(sqlmock.NewResult(1, 1))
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
			ur := users.NewUserRepository(db, nil)
			err = ur.ChangePassword(context.Background(), id, password)
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Exist error: %v", err)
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

func TestChangeImage(t *testing.T) {
	var (
		avatar = "123.png"
		id     = uint32(1)
	)
	cases := []struct {
		name    string
		job     func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB)
		isError bool
	}{
		{
			name: "Cash error. Update error",
			job: func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB) {
				cash.On("DelUserByUd", context.Background(), id).Return(errors.New("error"))
				mock.ExpectQuery("UPDATE users SET avatar").WillReturnError(sql.ErrConnDone)
			},
			isError: true,
		},
		{
			name: "Update error",
			job: func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB) {
				cash.On("DelUserByUd", context.Background(), id).Return(nil)
				mock.ExpectQuery("UPDATE users SET avatar").WillReturnError(sql.ErrConnDone)
			},
			isError: true,
		},
		{
			name: "Good test. Cassh error",
			job: func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB) {
				cash.On("DelUserByUd", context.Background(), id).Return(nil)
				mock.ExpectExec("UPDATE users SET avatar").WillReturnResult(sqlmock.NewResult(1, 1))
				cash.On("DelUserByUd", context.Background(), id).Return(errors.New("error"))
			},
			isError: false,
		},
		{
			name: "Good test",
			job: func(mock sqlmock.Sqlmock, cash *users_test.MockCashDB) {
				cash.On("DelUserByUd", context.Background(), id).Return(nil)
				mock.ExpectExec("UPDATE users SET avatar").WillReturnResult(sqlmock.NewResult(1, 1))
				cash.On("DelUserByUd", context.Background(), id).Return(nil)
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
			cash := users_test.NewMockCashDB(t)
			ur := users.NewUserRepository(db, cash)
			c.job(mock, cash)
			err = ur.ChangeImage(context.Background(), id, avatar)
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Exist error: %v", err)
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
