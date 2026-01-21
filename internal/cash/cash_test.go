//go:build unit

package cash_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/go-redis/redismock/v9"
	"github.com/stretchr/testify/assert"
	"gitlab.com/Linkimania/Me/internal/cash"
	"gitlab.com/Linkimania/Me/internal/users"
)

func TestSetUserById(t *testing.T) {
	var (
		id   = uint32(1)
		idDB = "user:1"
		user = &users.User{
			Username: "Gena",
			Email:    "test@",
			Image:    "ava",
			Id:       "1",
		}
	)
	cases := []struct {
		name    string
		job     func(mock redismock.ClientMock)
		isError bool
	}{
		{
			name:    "DB error. Hset",
			isError: true,
			job: func(mock redismock.ClientMock) {
				mock.ExpectTxPipeline()
				mock.ExpectHSet(idDB, user).SetErr(errors.New("errors"))
			},
		},
		{
			name:    "DB error. Expire",
			isError: true,
			job: func(mock redismock.ClientMock) {
				mock.ExpectTxPipeline()
				mock.ExpectHSet(idDB, user).SetVal(1)
				mock.ExpectExpire(idDB, time.Hour).SetErr(errors.New("errors"))
			},
		},
		{
			name:    "Good test",
			isError: false,
			job: func(mock redismock.ClientMock) {
				mock.ExpectTxPipeline()
				mock.ExpectHSet(idDB, user).SetVal(1)
				mock.ExpectExpire(idDB, time.Hour).SetVal(true)
				mock.ExpectTxPipelineExec()
			},
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			db, mock := redismock.NewClientMock()
			if c.job != nil {
				c.job(mock)
			}

			cash := cash.NewCashDB(db)
			ctx := context.Background()
			cash.SetUserById(ctx, id, user)

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Error(err)
			}
		})
		if !ok {
			break
		}
	}
}

func TestGetUserById(t *testing.T) {
	var (
		id   = uint32(1)
		idDB = "user:1"
		user = &users.User{
			Username: "Gena",
			Email:    "test@",
			Image:    "ava",
			Id:       "1",
		}
	)
	cases := []struct {
		name    string
		job     func(mock redismock.ClientMock)
		isError bool
		want    *users.User
	}{
		{
			name:    "DB error Get",
			isError: true,
			job: func(mock redismock.ClientMock) {
				mock.ExpectHGetAll(idDB).SetErr(errors.New("errors"))
			},
		},
		{
			name:    "DB error. Empty",
			isError: true,
			job: func(mock redismock.ClientMock) {
				data := map[string]string{}
				mock.ExpectHGetAll(idDB).SetVal(data)
			},
		},
		{
			name:    "Good test",
			isError: false,
			job: func(mock redismock.ClientMock) {
				data := map[string]string{
					"username": user.Username,
					"email":    user.Email,
					"id":       user.Id,
					"image":    user.Image,
				}
				mock.ExpectHGetAll(idDB).SetVal(data)
			},
			want: user,
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			db, mock := redismock.NewClientMock()
			if c.job != nil {
				c.job(mock)
			}

			cash := cash.NewCashDB(db)
			ctx := context.Background()
			got := cash.GetUserById(ctx, id)

			if !assert.Equal(t, c.want, got) {
				t.Fatalf("Want: %v\nGot: %v", c.want, got)
			}

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Error(err)
			}
		})
		if !ok {
			break
		}
	}
}

func TestDelUserById(t *testing.T) {
	var (
		id   = uint32(1)
		idDB = "user:1"
	)
	cases := []struct {
		name    string
		job     func(mock redismock.ClientMock)
		isError bool
		want    *users.User
	}{
		{
			name:    "DB error",
			isError: true,
			job: func(mock redismock.ClientMock) {
				mock.ExpectDel(idDB).SetErr(errors.New("errors"))
			},
		},
		{
			name:    "Good Test",
			isError: false,
			job: func(mock redismock.ClientMock) {
				mock.ExpectDel(idDB).SetVal(1)
			},
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			db, mock := redismock.NewClientMock()
			if c.job != nil {
				c.job(mock)
			}

			cash := cash.NewCashDB(db)
			ctx := context.Background()
			synctest.Test(t, func(t *testing.T) {
				cash.DelUserByUd(ctx, id)
			})

			if err := mock.ExpectationsWereMet(); err != nil {
				t.Error(err)
			}
		})
		if !ok {
			break
		}
	}
}
