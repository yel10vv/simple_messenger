//go:build unit

package chats_test

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/mock"

	"gitlab.com/Linkimania/Me/internal/chats"
	chats_test "gitlab.com/Linkimania/Me/internal/mocks/chats"
)

func TestAddNewMessage(t *testing.T) {
	var (
		idChat   = uint32(1)
		idSender = uint32(1)
		text     = "HEE"
	)
	cases := []struct {
		name    string
		job     func(mock sqlmock.Sqlmock)
		isError bool
	}{
		{
			name: "DB error",
			job: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec("INSERT INTO messages").WillReturnError(sql.ErrConnDone)
			},
			isError: true,
		},
		{
			name: "Ok",
			job: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec("INSERT INTO messages").WillReturnResult(sqlmock.NewResult(1, 1))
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
			crud := chats.NewMessageDB()
			err = crud.AddNewMessage(context.Background(), db, idChat, idSender, text, time.Now().UTC())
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

func TestCreateMessageDB(t *testing.T) {
	var (
		idChat   = uint32(1)
		idSender = uint32(1)
		text     = "HEE"
	)
	cases := []struct {
		name    string
		job     func(mock *chats_test.MockMessageI)
		want    *chats.Message
		isError bool
	}{
		{
			name: "Error AddNewChat",
			job: func(mo *chats_test.MockMessageI) {
				mo.On("AddNewMessage", mock.Anything, mock.Anything, idChat, idSender, text, mock.Anything).Return(errors.New("error"))
			},
			isError: true,
		},
		{
			name: "OK",
			job: func(mo *chats_test.MockMessageI) {
				mo.On("AddNewMessage", mock.Anything, mock.Anything, idChat, idSender, text, mock.Anything).Return(nil)
			},
			isError: false,
			want: &chats.Message{
				Text: text,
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
			crud := chats_test.NewMockMessageI(t)
			c.job(crud)
			cr := chats.NewMessageRepository(db, crud)
			res, err := cr.CreateMessage(context.Background(), idChat, idSender, text)
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Exist chat: %v", err)
			}
			if c.want.Text != res.Text {
				t.Fatalf("Want: %v \n Got: %v\n", c.want, res)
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

func TestGetListMessagesFromDB(t *testing.T) {
	var (
		idRecipient = uint32(2)
		idSender    = uint32(1)
		data        = []*chats.Message{
			&chats.Message{
				Text:     "Hee",
				Time:     time.Now().UTC(),
				IDSender: 1,
			},
		}
	)
	cases := []struct {
		name    string
		job     func(mock sqlmock.Sqlmock)
		isError bool
		want    []*chats.Message
	}{
		{
			name: "DB error",
			job: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT m.text, m.sender_id, m.sent_at").WillReturnError(sql.ErrConnDone)
			},
			isError: true,
		},
		{
			name: "No rows",
			job: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT m.text, m.sender_id, m.sent_at").WillReturnError(sql.ErrNoRows)
			},
			isError: false,
			want:    []*chats.Message{},
		},
		{
			name: "Scan error",
			job: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"text", "sender_id"}).AddRow(
					data[0].Text, data[0].Time,
				) //.RowError(0, sql.ErrNoRows)
				mock.ExpectQuery("SELECT m.text, m.sender_id, m.sent_at").WillReturnRows(rows)
			},
			isError: true,
		},
		{
			name: "Rows error",
			job: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"text", "sender_id", "sent_at"}).AddRow(
					data[0].Text, data[0].IDSender, data[0].Time,
				).RowError(0, sql.ErrNoRows)
				mock.ExpectQuery("SELECT m.text, m.sender_id, m.sent_at").WillReturnRows(rows)
			},
			isError: true,
		},
		{
			name: "Ok",
			job: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"text", "sender_id", "sent_at"}).AddRow(
					data[0].Text, data[0].IDSender, data[0].Time,
				)
				mock.ExpectQuery("SELECT m.text, m.sender_id, m.sent_at").WillReturnRows(rows)
			},
			isError: false,
			want:    data,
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
			crud := chats.NewMessageDB()
			res, err := crud.GetListMessagesFromDB(context.Background(), db, idSender, idRecipient)
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Exist chat: %v", err)
			}
			if !reflect.DeepEqual(c.want, res) {
				t.Fatalf("Want: %v \n Got: %v\n", c.want, res)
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

func TestGetListMessagesDB(t *testing.T) {
	var (
		idSender    = uint32(1)
		idRecipient = uint32(2)
		data        = []*chats.Message{
			&chats.Message{
				Text:     "Hee",
				Time:     time.Now().UTC(),
				IDSender: 1,
			},
		}
	)
	cases := []struct {
		name    string
		job     func(mock *chats_test.MockMessageI)
		want    []*chats.Message
		isError bool
	}{
		{
			name: "Error GetListMessagesFromDB",
			job: func(mo *chats_test.MockMessageI) {
				mo.On("GetListMessagesFromDB", mock.Anything, mock.Anything, idSender, idRecipient).Return(nil, errors.New("error"))
			},
			isError: true,
		},
		{
			name: "OK",
			job: func(mo *chats_test.MockMessageI) {
				mo.On("GetListMessagesFromDB", mock.Anything, mock.Anything, idSender, idRecipient).Return(data, nil)
			},
			isError: false,
			want:    data,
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
			crud := chats_test.NewMockMessageI(t)
			c.job(crud)
			cr := chats.NewMessageRepository(db, crud)
			res, err := cr.GetListMessages(context.Background(), idSender, idRecipient)
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Exist chat: %v", err)
			}
			if !reflect.DeepEqual(c.want, res) {
				t.Fatalf("Want: %v \n Got: %v\n", c.want, res)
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
