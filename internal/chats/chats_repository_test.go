//go:build unit

package chats_test

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/mock"
	"gitlab.com/Linkimania/Me/internal/chats"
	chats_test "gitlab.com/Linkimania/Me/internal/mocks/chats"
)

func TestCheckChat(t *testing.T) {
	var (
		idChat      = uint32(1)
		idSender    = uint32(1)
		idRecipient = uint32(2)
	)
	cases := []struct {
		name    string
		job     func(mock sqlmock.Sqlmock)
		wantId  uint32
		wantOk  bool
		isError bool
	}{
		{
			name: "Exist Chat",
			job: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"chat_id"}).AddRow(idChat)
				mock.ExpectQuery("SELECT cm1.chat_id FROM chat_members cm1").WillReturnRows(rows)
			},
			wantId:  idChat,
			wantOk:  true,
			isError: false,
		},
		{
			name: "Not exist Chat",
			job: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT cm1.chat_id FROM chat_members cm1").WillReturnError(sql.ErrNoRows)
			},
			wantId:  0,
			wantOk:  false,
			isError: false,
		},
		{
			name: "DB error",
			job: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT cm1.chat_id FROM chat_members cm1").WillReturnError(sql.ErrConnDone)
			},
			wantId:  0,
			wantOk:  false,
			isError: true,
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
			crud := chats.NewChatDB()
			res, ok, err := crud.CheckChat(context.Background(), db, idSender, idRecipient)
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Exist chat: %v", err)
			}
			if c.wantId != res {
				t.Fatalf("Want: %v \n Got: %v\n", c.wantId, res)
			}
			if c.wantOk != ok {
				t.Fatalf("Want: %v \n Got: %v\n", c.wantOk, ok)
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

func TestCheckExistChat(t *testing.T) {
	var (
		idChat      = uint32(1)
		idSender    = uint32(1)
		idRecipient = uint32(2)
	)
	cases := []struct {
		name    string
		job     func(mock *chats_test.MockChatI)
		wantId  uint32
		wantOk  bool
		isError bool
	}{
		{
			name: "Error",
			job: func(mo *chats_test.MockChatI) {
				mo.On("CheckChat", mock.Anything, mock.Anything, idSender, idRecipient).Return(uint32(-0), false, errors.New("error"))
			},
			wantOk:  false,
			isError: true,
		},
		{
			name: "Not Exist Chat",
			job: func(mo *chats_test.MockChatI) {
				mo.On("CheckChat", mock.Anything, mock.Anything, idSender, idRecipient).Return(uint32(0), false, nil)
			},
			wantOk:  false,
			isError: false,
			wantId:  0,
		},
		{
			name: "Exist Chat",
			job: func(mo *chats_test.MockChatI) {
				mo.On("CheckChat", mock.Anything, mock.Anything, idSender, idRecipient).Return(idChat, true, nil)
			},
			wantId:  idChat,
			wantOk:  true,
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
			crud := chats_test.NewMockChatI(t)
			c.job(crud)
			cr := chats.NewChatRepository(db, crud)
			res, ok, err := cr.CheckExistChat(context.Background(), idSender, idRecipient)
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Exist chat: %v", err)
			}
			if c.wantId != res {
				t.Fatalf("Want: %v \n Got: %v\n", c.wantId, res)
			}
			if c.wantOk != ok {
				t.Fatalf("Want: %v \n Got: %v\n", c.wantOk, ok)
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

func TestAddNewChat(t *testing.T) {
	var (
		idChat = uint32(1)
	)
	cases := []struct {
		name    string
		job     func(mock sqlmock.Sqlmock)
		want    uint32
		isError bool
	}{
		{
			name: "DB error",
			job: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("INSERT INTO chats").WillReturnError(sql.ErrConnDone)
			},
			isError: true,
		},
		{
			name: "Exist Chat",
			job: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id"}).AddRow(idChat)
				mock.ExpectQuery("INSERT INTO chats").WillReturnRows(rows)
			},
			want:    idChat,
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
			crud := chats.NewChatDB()
			res, err := crud.AddNewChat(context.Background(), db)
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Exist chat: %v", err)
			}
			if c.want != res {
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

func TestAddMembersToChat(t *testing.T) {
	var (
		idChat      = uint32(1)
		idSender    = uint32(1)
		idRecipient = uint32(2)
	)
	cases := []struct {
		name    string
		job     func(mock sqlmock.Sqlmock)
		want    uint32
		isError bool
	}{
		{
			name: "DB error",
			job: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec("INSERT INTO chat_members").WillReturnError(sql.ErrConnDone)
			},
			isError: true,
		},
		{
			name: "Exist Chat",
			job: func(mock sqlmock.Sqlmock) {
				mock.ExpectExec("INSERT INTO chat_members").WillReturnResult(sqlmock.NewResult(1, 1))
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
			crud := chats.NewChatDB()
			err = crud.AddMembersToChat(context.Background(), db, idChat, idSender, idRecipient)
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

func TestCreateChatDB(t *testing.T) {
	var (
		idChat      = uint32(1)
		idSender    = uint32(1)
		idRecipient = uint32(2)
	)
	cases := []struct {
		name    string
		job     func(mock *chats_test.MockChatI, db sqlmock.Sqlmock)
		want    uint32
		isError bool
	}{
		{
			name: "Error transaction",
			job: func(mo *chats_test.MockChatI, db sqlmock.Sqlmock) {
				db.ExpectBegin().WillReturnError(sql.ErrConnDone)
			},
			isError: true,
		},
		{
			name: "Error AddNewChat",
			job: func(mo *chats_test.MockChatI, db sqlmock.Sqlmock) {
				db.ExpectBegin()
				mo.On("AddNewChat", mock.Anything, mock.Anything).Return(uint32(0), errors.New("error"))
			},
			isError: true,
		},
		{
			name: "Error AddMembersToChat",
			job: func(mo *chats_test.MockChatI, db sqlmock.Sqlmock) {
				db.ExpectBegin()
				mo.On("AddNewChat", mock.Anything, mock.Anything).Return(idChat, nil)
				mo.On("AddMembersToChat", mock.Anything, mock.Anything, idChat, idSender, idRecipient).Return(errors.New("error"))
			},
			isError: true,
		},
		{
			name: "Error commit",
			job: func(mo *chats_test.MockChatI, db sqlmock.Sqlmock) {
				db.ExpectBegin()
				mo.On("AddNewChat", mock.Anything, mock.Anything).Return(idChat, nil)
				mo.On("AddMembersToChat", mock.Anything, mock.Anything, idChat, idSender, idRecipient).Return(nil)
				db.ExpectCommit().WillReturnError(sql.ErrConnDone)
			},
			isError: true,
		},
		{
			name: "Good test",
			job: func(mo *chats_test.MockChatI, db sqlmock.Sqlmock) {
				db.ExpectBegin()
				mo.On("AddNewChat", mock.Anything, mock.Anything).Return(idChat, nil)
				mo.On("AddMembersToChat", mock.Anything, mock.Anything, idChat, idSender, idRecipient).Return(nil)
				db.ExpectCommit()
			},
			isError: false,
			want:    idChat,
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
			crud := chats_test.NewMockChatI(t)
			c.job(crud, mock)
			cr := chats.NewChatRepository(db, crud)
			res, err := cr.CreateChat(context.Background(), idSender, idRecipient)
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("Exist chat: %v", err)
			}
			if c.want != res {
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

func TestGetListChatsDB(t *testing.T) {
	var (
		idUser     = uint32(1)
		test_chats = []*chats.Chat{
			&chats.Chat{
				Username: "Vas",
				IDSender: "1",
				Text:     "dfdf",
				ID:       "1",
			},
		}
	)
	cases := []struct {
		name    string
		job     func(mock sqlmock.Sqlmock)
		want    []*chats.Chat
		isError bool
	}{
		{
			name: "DB error",
			job: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery("SELECT u.id, u.username,").WillReturnError(sql.ErrConnDone)
			},
			isError: true,
		},
		{
			name: "Scan error",
			job: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"username", "avatar", "text", "sent_at"}).AddRow(
					test_chats[0].Username, test_chats[0].Avatar, test_chats[0].Text, test_chats[0].Time,
				)
				mock.ExpectQuery("SELECT u.id, u.username,").WillReturnRows(rows)
			},
			isError: true,
		},
		{
			name: "Rows.Err",
			job: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id", "username", "avatar", "text", "sent_at", "sender_id"}).AddRow(idUser,
					test_chats[0].Username, test_chats[0].Avatar, test_chats[0].Text, test_chats[0].Time, test_chats[0].IDSender,
				).RowError(0, sql.ErrNoRows)
				mock.ExpectQuery("SELECT u.id, u.username,").WillReturnRows(rows)
			},
			isError: true,
		},
		{
			name: "Ok",
			job: func(mock sqlmock.Sqlmock) {
				rows := sqlmock.NewRows([]string{"id", "username", "avatar", "text", "sent_at", "sender_id"}).AddRow(idUser,
					test_chats[0].Username, test_chats[0].Avatar, test_chats[0].Text, test_chats[0].Time, test_chats[0].IDSender,
				)
				mock.ExpectQuery("SELECT u.id, u.username,").WillReturnRows(rows)
			},
			isError: false,
			want:    test_chats,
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
			crud := chats.NewChatDB()
			res, err := crud.GetListChatsDB(context.Background(), db, idUser)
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

func TestGetListChats(t *testing.T) {
	var (
		idUser     = uint32(1)
		test_chats = []*chats.Chat{
			&chats.Chat{
				Username: "Vas",
				IDSender: "1",
				Text:     "dfdf",
			},
		}
	)
	cases := []struct {
		name    string
		job     func(mock *chats_test.MockChatI)
		want    []*chats.Chat
		isError bool
	}{
		{
			name: "Error",
			job: func(mo *chats_test.MockChatI) {
				mo.On("GetListChatsDB", mock.Anything, mock.Anything, idUser).Return(nil, errors.New("error"))
			},
			isError: true,
		},
		{
			name: "Error",
			job: func(mo *chats_test.MockChatI) {
				mo.On("GetListChatsDB", mock.Anything, mock.Anything, idUser).Return(test_chats, nil)
			},
			isError: false,
			want:    test_chats,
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
			crud := chats_test.NewMockChatI(t)
			c.job(crud)
			cr := chats.NewChatRepository(db, crud)
			res, err := cr.GetListChats(context.Background(), idUser)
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
