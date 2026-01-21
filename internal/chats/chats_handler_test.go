//go:build unit

package chats_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/d4l3k/messagediff"
	"github.com/stretchr/testify/mock"
	"gitlab.com/Linkimania/Me/internal/auth"
	"gitlab.com/Linkimania/Me/internal/chats"
	chats_test "gitlab.com/Linkimania/Me/internal/mocks/chats"
	"gitlab.com/Linkimania/Me/internal/users"
)

func TestGetPageChats(t *testing.T) {
	var (
		id   = "1"
		idDB = uint32(1)
		user = &users.User{
			Username: "Gena",
		}
	)
	cases := []struct {
		name   string
		code   int
		key    auth.Key
		value  string
		before func(*chats_test.MockChatUC, *chats_test.MockChatTS, *httptest.ResponseRecorder)
	}{
		{
			name:  "UC error",
			code:  http.StatusInternalServerError,
			key:   auth.AuthUserId,
			value: id,
			before: func(uc *chats_test.MockChatUC, ts *chats_test.MockChatTS, w *httptest.ResponseRecorder) {
				uc.On("Profile", mock.Anything, idDB).Return(nil, errors.New("error"))
			},
		},
		{
			name:  "Good test",
			code:  http.StatusOK,
			key:   auth.AuthUserId,
			value: id,
			before: func(uc *chats_test.MockChatUC, ts *chats_test.MockChatTS, w *httptest.ResponseRecorder) {
				uc.On("Profile", mock.Anything, idDB).Return(user, nil)
				data := map[string]any{
					"Username": user.Username,
				}
				ts.On("Render", mock.Anything, w, "chats.html", data)
			},
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			uc := chats_test.NewMockChatUC(t)
			templetSt := chats_test.NewMockChatTS(t)
			ch := chats.NewChatHanlder(uc, templetSt)
			ctx := context.WithValue(context.Background(), c.key, c.value)
			req := httptest.NewRequest("GET", "/chats", nil)
			req = req.WithContext(ctx)
			w := httptest.NewRecorder()
			if c.before != nil {
				c.before(uc, templetSt, w)
			}
			ch.GetPageChats(w, req)
			if w.Code != c.code {
				t.Fatalf("Wrong code.\nWant: %v.\nHave: %v", c.code, w.Code)
			}
		})
		if !ok {
			break
		}
	}
}

func TestGetListChatse(t *testing.T) {
	var (
		id      = "1"
		idDB    = uint32(1)
		chatsDB = []*chats.Chat{
			&chats.Chat{
				Username: "Gena",
			},
		}
	)
	cases := []struct {
		name   string
		code   int
		key    auth.Key
		value  string
		before func(*chats_test.MockChatUC)
		want   *chats.ChatsListResp
	}{
		{
			name:  "UC error",
			code:  http.StatusUnprocessableEntity,
			key:   auth.AuthUserId,
			value: id,
			before: func(dbC *chats_test.MockChatUC) {
				dbC.On("ListChats", mock.Anything, idDB).Return(nil, errors.New("error"))
			},
		},
		{
			name:  "Good Test",
			code:  http.StatusOK,
			key:   auth.AuthUserId,
			value: id,
			before: func(dbC *chats_test.MockChatUC) {
				dbC.On("ListChats", mock.Anything, idDB).Return(chatsDB, nil)
			},
			want: &chats.ChatsListResp{
				Chats: []*chats.ChatResp{
					&chats.ChatResp{
						Username: "Gena",
					},
				},
			},
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			uc := chats_test.NewMockChatUC(t)
			ch := chats.NewChatHanlder(uc, nil)
			ctx := context.WithValue(context.Background(), c.key, c.value)
			req := httptest.NewRequest("GET", "/chats/list", nil)
			req = req.WithContext(ctx)
			w := httptest.NewRecorder()
			if c.before != nil {
				c.before(uc)
			}
			ch.GetListChats(w, req)
			if w.Code != c.code {
				t.Fatalf("Wrong code.\nWant: %v.\nHave: %v", c.code, w.Code)
			}
			if c.want != nil {
				respBody, err := io.ReadAll(w.Body)
				if err != nil {
					t.Fatalf("request error: %v", err)
				}
				got := &chats.ChatsListResp{}
				got.Chats = []*chats.ChatResp{}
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

func TestGetListMessages(t *testing.T) {
	var (
		id            = "1"
		idDB          = uint32(1)
		idRecipient   = "2"
		idRecipientDB = uint32(2)
		user          = &users.User{
			Username: "Gena",
		}
		mess = []*chats.Message{
			&chats.Message{
				Text: "Hello",
			},
		}
	)
	cases := []struct {
		name   string
		code   int
		key    auth.Key
		value  string
		idChat string
		before func(*chats_test.MockChatUC)
		want   *chats.MessageListResp
	}{
		{
			name:  "ID in Path invalid",
			code:  http.StatusUnprocessableEntity,
			key:   auth.AuthUserId,
			value: id,
		},
		{
			name:   "ID in Path invalid2",
			code:   http.StatusUnprocessableEntity,
			key:    auth.AuthUserId,
			value:  id,
			idChat: "idsdf",
		},
		{
			name:   "UC error.",
			code:   http.StatusUnprocessableEntity,
			key:    auth.AuthUserId,
			value:  id,
			idChat: "id" + idRecipient,
			before: func(uc *chats_test.MockChatUC) {
				uc.On("ListMessages", mock.Anything, idDB, idRecipientDB).Return(nil, nil, errors.New("error"))
			},
		},
		{
			name:   "Good Test.",
			code:   http.StatusOK,
			key:    auth.AuthUserId,
			value:  id,
			idChat: "id" + idRecipient,
			before: func(uc *chats_test.MockChatUC) {
				uc.On("ListMessages", mock.Anything, idDB, idRecipientDB).Return(mess, user, nil)
			},
			want: &chats.MessageListResp{
				Username: user.Username,
				Messages: []*chats.MessageResp{
					&chats.MessageResp{
						Text: "Hello",
					},
				},
			},
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			uc := chats_test.NewMockChatUC(t)
			ch := chats.NewChatHanlder(uc, nil)
			ctx := context.WithValue(context.Background(), c.key, c.value)
			req := httptest.NewRequest("GET", "/api/chats/id"+id+"/messages", nil)
			req = req.WithContext(ctx)
			req.SetPathValue("idChat", c.idChat)
			w := httptest.NewRecorder()
			if c.before != nil {
				c.before(uc)
			}
			ch.GetListMessages(w, req)
			if w.Code != c.code {
				t.Fatalf("Wrong code.\nWant: %v.\nHave: %v", c.code, w.Code)
			}
			if c.want != nil {
				respBody, err := io.ReadAll(w.Body)
				if err != nil {
					t.Fatalf("request error: %v", err)
				}
				got := &chats.MessageListResp{}
				got.Messages = []*chats.MessageResp{}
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

func TestSendMessageHandler(t *testing.T) {
	var (
		id            = "1"
		text          = "text"
		idDB          = uint32(1)
		idRecipientDB = uint32(2)
	)
	cases := []struct {
		name   string
		code   int
		key    auth.Key
		value  string
		idChat string
		before func(*chats_test.MockChatUC)
		data   string
	}{
		{
			name:  "Json error",
			code:  http.StatusUnprocessableEntity,
			key:   auth.AuthUserId,
			value: id,
			data:  fmt.Sprintf(`{"message":{"text""%v"}}`, text),
		},
		{
			name:   "idChat invalid",
			code:   http.StatusUnprocessableEntity,
			key:    auth.AuthUserId,
			value:  id,
			data:   fmt.Sprintf(`{"message":{"text":"%v"}}`, text),
			idChat: "idsdf",
		},
		{
			name:   "idChat invalid2",
			code:   http.StatusUnprocessableEntity,
			key:    auth.AuthUserId,
			value:  id,
			data:   fmt.Sprintf(`{"message":{"text":"%v"}}`, text),
			idChat: "rtr",
		},
		{
			name:   "UC error.",
			code:   http.StatusUnprocessableEntity,
			key:    auth.AuthUserId,
			value:  id,
			data:   fmt.Sprintf(`{"message":{"text":"%v"}}`, text),
			idChat: "id2",
			before: func(uc *chats_test.MockChatUC) {
				uc.On("SendMessage", mock.Anything, idDB, idRecipientDB, text).Return(errors.New("error"))
			},
		},
		{
			name:   "Good test.",
			code:   http.StatusOK,
			key:    auth.AuthUserId,
			value:  id,
			data:   fmt.Sprintf(`{"message":{"text":"%v"}}`, text),
			idChat: "id2",
			before: func(uc *chats_test.MockChatUC) {
				uc.On("SendMessage", mock.Anything, idDB, idRecipientDB, text).Return(nil)
			},
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			uc := chats_test.NewMockChatUC(t)
			ch := chats.NewChatHanlder(uc, nil)
			ctx := context.WithValue(context.Background(), c.key, c.value)
			req := httptest.NewRequest("POST", "/chats/id"+id, bytes.NewBuffer([]byte(c.data)))
			req = req.WithContext(ctx)
			req.SetPathValue("idChat", c.idChat)
			w := httptest.NewRecorder()
			if c.before != nil {
				c.before(uc)
			}
			ch.SendMessageHandler(w, req)
			if w.Code != c.code {
				t.Fatalf("Wrong code.\nWant: %v.\nHave: %v", c.code, w.Code)
			}
		})
		if !ok {
			break
		}
	}
}
