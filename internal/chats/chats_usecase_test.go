//go:build unit

package chats_test

import (
	"context"
	"errors"
	"log"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gitlab.com/Linkimania/Me/internal/chats"
	chats_test "gitlab.com/Linkimania/Me/internal/mocks/chats"
	"gitlab.com/Linkimania/Me/internal/users"
)

func TestProfile(t *testing.T) {
	var (
		id   = uint32(1)
		user = &users.User{
			Username: "Gena",
			Email:    "test@",
			Image:    "ava.",
			Id:       "1",
		}
	)
	cases := []struct {
		name    string
		isError bool
		before  func(*chats_test.MockUserRepo)
		want    *users.User
	}{
		{
			name:    "DB error",
			isError: true,
			before: func(mur *chats_test.MockUserRepo) {
				mur.On("GetUser", mock.Anything, id).Return(nil, errors.New("error"))
			},
		},
		{
			name:    "Good test",
			isError: false,
			before: func(mur *chats_test.MockUserRepo) {
				mur.On("GetUser", mock.Anything, id).Return(user, nil)
			},
			want: user,
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			dbUser := chats_test.NewMockUserRepo(t)
			uc := chats.NewChatUseCase(nil, nil, dbUser, nil, nil)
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
				t.Fatalf("error: %v", err)
			}
			if !assert.Equal(t, c.want, got) {
				t.Fatalf("\nWant: %v\nGot: %v", c.want, got)
			}
		})
		if !ok {
			break
		}
	}
}

func TestListChats(t *testing.T) {
	var (
		id   = uint32(1)
		chat = []*chats.Chat{
			&chats.Chat{
				ID:       "1",
				Username: "qwe",
			},
		}
	)
	cases := []struct {
		name    string
		isError bool
		before  func(*chats_test.MockChatRepo)
		want    []*chats.Chat
	}{
		{
			name:    "DB error",
			isError: true,
			before: func(mur *chats_test.MockChatRepo) {
				mur.On("GetListChats", mock.Anything, id).Return(nil, errors.New("error"))
			},
		},
		{
			name:    "Good test",
			isError: false,
			before: func(mur *chats_test.MockChatRepo) {
				mur.On("GetListChats", mock.Anything, id).Return(chat, nil)
			},
			want: chat,
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			dbChat := chats_test.NewMockChatRepo(t)
			uc := chats.NewChatUseCase(dbChat, nil, nil, nil, nil)
			if c.before != nil {
				c.before(dbChat)
			}
			got, err := uc.ListChats(context.Background(), id)
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("error: %v", err)
			}
			if !assert.Equal(t, c.want, got) {
				t.Fatalf("\nWant: %v\nGot: %v", c.want, got)
			}
		})
		if !ok {
			break
		}
	}
}

func TestListMessages(t *testing.T) {
	var (
		id          = uint32(1)
		idRecipient = uint32(2)
		user        = &users.User{
			Username: "Gena",
			Email:    "test@",
			Image:    "ava.",
			Id:       "1",
		}
		mess = []*chats.Message{
			&chats.Message{
				Text: "hello",
			},
		}
	)
	cases := []struct {
		name     string
		isError  bool
		before   func(*chats_test.MockUserRepo, *chats_test.MockMessageRepo)
		wantMess []*chats.Message
		wantUser *users.User
	}{
		{
			name:    "DB error 1",
			isError: true,
			before: func(mur *chats_test.MockUserRepo, mes *chats_test.MockMessageRepo) {
				mur.On("GetUser", mock.Anything, idRecipient).Return(nil, errors.New("error"))
			},
		},
		{
			name:    "DB error 2",
			isError: true,
			before: func(mur *chats_test.MockUserRepo, mes *chats_test.MockMessageRepo) {
				mur.On("GetUser", mock.Anything, idRecipient).Return(user, nil)
				mes.On("GetListMessages", mock.Anything, id, idRecipient).Return(nil, errors.New("error"))
			},
		},
		{
			name:    "Good test",
			isError: false,
			before: func(mur *chats_test.MockUserRepo, mes *chats_test.MockMessageRepo) {
				mur.On("GetUser", mock.Anything, idRecipient).Return(user, nil)
				mes.On("GetListMessages", mock.Anything, id, idRecipient).Return(mess, nil)
			},
			wantMess: mess,
			wantUser: user,
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			dbUser := chats_test.NewMockUserRepo(t)
			dbMess := chats_test.NewMockMessageRepo(t)
			uc := chats.NewChatUseCase(nil, dbMess, dbUser, nil, nil)
			if c.before != nil {
				c.before(dbUser, dbMess)
			}
			got_chats, got_user, err := uc.ListMessages(context.Background(), id, idRecipient)
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("error: %v", err)
			}
			if !assert.Equal(t, c.wantMess, got_chats) {
				t.Fatalf("\nWant: %v\nGot: %v", c.wantMess, got_chats)
			}
			if !assert.Equal(t, c.wantUser, got_user) {
				t.Fatalf("\nWant: %v\nGot: %v", c.wantUser, got_user)
			}
		})
		if !ok {
			break
		}
	}
}

func TestCreateChat(t *testing.T) {
	var (
		idDB          = uint32(1)
		idRecipientDB = uint32(2)
		idChat        = uint32(1)
		user          = &users.User{
			Username: "Gena",
		}
	)
	cases := []struct {
		name    string
		idChat  uint32
		before  func(*chats_test.MockUserRepo, *chats_test.MockChatRepo, *chats_test.MockMessageRepo, *chats_test.MockChatWSI)
		want    uint32
		isError bool
	}{
		{
			name:    "DB error",
			isError: true,
			before: func(dbUser *chats_test.MockUserRepo, mcr *chats_test.MockChatRepo, mmr *chats_test.MockMessageRepo, ws *chats_test.MockChatWSI) {
				mcr.On("CreateChat", mock.Anything, idDB, idRecipientDB).Return(uint32(0), errors.New("error"))
			},
		},
		{
			name:    "Good test. DB error 2",
			isError: false,
			before: func(dbUser *chats_test.MockUserRepo, mcr *chats_test.MockChatRepo, mmr *chats_test.MockMessageRepo, ws *chats_test.MockChatWSI) {
				mcr.On("CreateChat", mock.Anything, idDB, idRecipientDB).Return(idChat, nil)
				ws.On("SendMessageToWS", mock.Anything, idRecipientDB, mock.Anything).Return(nil)
				dbUser.On("GetUser", mock.Anything, idRecipientDB).Return(nil, errors.New("error"))
			},
			want: idChat,
		},
		{
			name:    "Good test",
			isError: false,
			before: func(dbUser *chats_test.MockUserRepo, mcr *chats_test.MockChatRepo, mmr *chats_test.MockMessageRepo, ws *chats_test.MockChatWSI) {
				mcr.On("CreateChat", mock.Anything, idDB, idRecipientDB).Return(idChat, nil)
				ws.On("SendMessageToWS", mock.Anything, idRecipientDB, mock.Anything).Return(nil)
				dbUser.On("GetUser", mock.Anything, idRecipientDB).Return(&users.User{Username: "Vasya"}, nil)
				ws.On("SendMessageToWS", mock.Anything, idDB, mock.Anything).Return(nil)
			},
			want: idChat,
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			dbUser := chats_test.NewMockUserRepo(t)
			dbMessage := chats_test.NewMockMessageRepo(t)
			dbChat := chats_test.NewMockChatRepo(t)
			ws := chats_test.NewMockChatWSI(t)
			cO := chats.NewCreaterObject(dbUser, dbChat, dbMessage, ws)
			if c.before != nil {
				c.before(dbUser, dbChat, dbMessage, ws)
			}
			res, err := cO.CreateChat(context.Background(), idDB, idRecipientDB, user)
			if c.isError {
				if err == nil {
					log.Fatal("Need error")
				}
				return
			}
			if err != nil {
				log.Fatalf("Exist error: %v", err)
			}
			if res != c.want {
				log.Fatalf("Want: %v\nGot: %v\n", c.want, res)
			}
		})
		if !ok {
			break
		}
	}
}

func TestCreateMessage(t *testing.T) {
	var (
		idDB          = uint32(1)
		idRecipientDB = uint32(2)
		text          = "Gena"
		idChat        = uint32(1)
	)
	cases := []struct {
		name    string
		idChat  uint32
		before  func(*chats_test.MockChatRepo, *chats_test.MockMessageRepo, *chats_test.MockChatWSI)
		isError bool
	}{
		{
			name:    "DB error",
			isError: true,
			before: func(mcr *chats_test.MockChatRepo, mmr *chats_test.MockMessageRepo, ws *chats_test.MockChatWSI) {
				mmr.On("CreateMessage", mock.Anything, idChat, idDB, text).Return(nil, errors.New("error"))
			},
		},
		{
			name:    "Good test",
			isError: false,
			before: func(mcr *chats_test.MockChatRepo, mmr *chats_test.MockMessageRepo, ws *chats_test.MockChatWSI) {
				mmr.On("CreateMessage", mock.Anything, idChat, idDB, text).Return(&chats.Message{Text: text}, nil)
				ws.On("SendMessageToWS", mock.Anything, idRecipientDB, mock.Anything).Return(nil)
				ws.On("SendMessageToWS", mock.Anything, idDB, mock.Anything).Return(nil)
			},
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			dbMessage := chats_test.NewMockMessageRepo(t)
			dbChat := chats_test.NewMockChatRepo(t)
			ws := chats_test.NewMockChatWSI(t)
			cO := chats.NewCreaterObject(nil, dbChat, dbMessage, ws)
			if c.before != nil {
				c.before(dbChat, dbMessage, ws)
			}
			err := cO.CreateMessage(context.Background(), idChat, idDB, idRecipientDB, text)
			if c.isError {
				if err == nil {
					log.Fatal("Need error")
				}
				return
			}
			if err != nil {
				log.Fatalf("Exist error: %v", err)
			}
		})
		if !ok {
			break
		}
	}
}

func TestSendMessage(t *testing.T) {
	var (
		id          = uint32(1)
		idRecipient = uint32(2)
		user        = &users.User{
			Username: "Gena",
			Email:    "test@",
			Image:    "ava.",
			Id:       "1",
		}
		text   = "Hello"
		idChat = uint32(1)
	)
	cases := []struct {
		name     string
		isError  bool
		before   func(*chats_test.MockChatRepo, *chats_test.MockUserRepo, *chats_test.MockCreater)
		wantMess []*chats.Message
		wantUser *users.User
	}{
		{
			name:    "DB error 1",
			isError: true,
			before: func(dbChat *chats_test.MockChatRepo, mur *chats_test.MockUserRepo, cr *chats_test.MockCreater) {
				mur.On("GetUser", mock.Anything, id).Return(nil, errors.New("error"))
			},
		},
		{
			name:    "DB error 2",
			isError: true,
			before: func(dbChat *chats_test.MockChatRepo, mur *chats_test.MockUserRepo, cr *chats_test.MockCreater) {
				mur.On("GetUser", mock.Anything, id).Return(user, nil)
				mur.On("GetUser", mock.Anything, idRecipient).Return(nil, errors.New("error"))
			},
		},
		{
			name:    "DB error 3",
			isError: true,
			before: func(dbChat *chats_test.MockChatRepo, mur *chats_test.MockUserRepo, cr *chats_test.MockCreater) {
				mur.On("GetUser", mock.Anything, id).Return(user, nil)
				mur.On("GetUser", mock.Anything, idRecipient).Return(user, nil)
				dbChat.On("CheckExistChat", mock.Anything, id, idRecipient).Return(uint32(0), false, errors.New("error"))
			},
		},
		{
			name:    "DB exist. CreateMessage error",
			isError: true,
			before: func(dbChat *chats_test.MockChatRepo, mur *chats_test.MockUserRepo, cr *chats_test.MockCreater) {
				mur.On("GetUser", mock.Anything, id).Return(user, nil)
				mur.On("GetUser", mock.Anything, idRecipient).Return(user, nil)
				dbChat.On("CheckExistChat", mock.Anything, id, idRecipient).Return(idChat, true, nil)
				cr.On("CreateMessage", mock.Anything, idChat, id, idRecipient, text).Return(errors.New("error"))
			},
		},
		{
			name:    "DB exist. Good",
			isError: false,
			before: func(dbChat *chats_test.MockChatRepo, mur *chats_test.MockUserRepo, cr *chats_test.MockCreater) {
				mur.On("GetUser", mock.Anything, id).Return(user, nil)
				mur.On("GetUser", mock.Anything, idRecipient).Return(user, nil)
				dbChat.On("CheckExistChat", mock.Anything, id, idRecipient).Return(idChat, true, nil)
				cr.On("CreateMessage", mock.Anything, idChat, id, idRecipient, text).Return(nil)
			},
		},
		{
			name:    "DB not exist. CreateChat error",
			isError: true,
			before: func(dbChat *chats_test.MockChatRepo, mur *chats_test.MockUserRepo, cr *chats_test.MockCreater) {
				mur.On("GetUser", mock.Anything, id).Return(user, nil)
				mur.On("GetUser", mock.Anything, idRecipient).Return(user, nil)
				dbChat.On("CheckExistChat", mock.Anything, id, idRecipient).Return(uint32(0), false, nil)
				cr.On("CreateChat", mock.Anything, id, idRecipient, user).Return(uint32(0), errors.New("error"))
			},
		},
		{
			name:    "DB not exist. CreateChat good.  CreateMessage error",
			isError: true,
			before: func(dbChat *chats_test.MockChatRepo, mur *chats_test.MockUserRepo, cr *chats_test.MockCreater) {
				mur.On("GetUser", mock.Anything, id).Return(user, nil)
				mur.On("GetUser", mock.Anything, idRecipient).Return(user, nil)
				dbChat.On("CheckExistChat", mock.Anything, id, idRecipient).Return(uint32(0), false, nil)
				cr.On("CreateChat", mock.Anything, id, idRecipient, user).Return(idChat, nil)
				cr.On("CreateMessage", mock.Anything, idChat, id, idRecipient, text).Return(errors.New("error"))
			},
		},
		{
			name:    "DB not exist. Good",
			isError: false,
			before: func(dbChat *chats_test.MockChatRepo, mur *chats_test.MockUserRepo, cr *chats_test.MockCreater) {
				mur.On("GetUser", mock.Anything, id).Return(user, nil)
				mur.On("GetUser", mock.Anything, idRecipient).Return(user, nil)
				dbChat.On("CheckExistChat", mock.Anything, id, idRecipient).Return(uint32(0), false, nil)
				cr.On("CreateChat", mock.Anything, id, idRecipient, user).Return(idChat, nil)
				cr.On("CreateMessage", mock.Anything, idChat, id, idRecipient, text).Return(nil)
			},
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			dbUser := chats_test.NewMockUserRepo(t)
			dbChat := chats_test.NewMockChatRepo(t)
			creater := chats_test.NewMockCreater(t)
			uc := chats.NewChatUseCase(dbChat, nil, dbUser, nil, creater)
			if c.before != nil {
				c.before(dbChat, dbUser, creater)
			}
			err := uc.SendMessage(context.Background(), id, idRecipient, text)
			if c.isError {
				if err == nil {
					t.Fatalf("Need error")
				}
				return
			}
			if err != nil {
				t.Fatalf("error: %v", err)
			}
		})
		if !ok {
			break
		}
	}
}
