//go:build unit

package chats_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"gitlab.com/Linkimania/Me/internal/auth"
	"gitlab.com/Linkimania/Me/internal/chats"
)

func TestWSHandler(t *testing.T) {
	var (
		id = "1"
	)
	cases := []struct {
		name   string
		before func(req *http.Request) *http.Request
		code   int
	}{
		{
			name: "Upgrade error",
			before: func(req *http.Request) *http.Request {
				ctx := context.WithValue(req.Context(), auth.AuthUserId, id)
				req = req.WithContext(ctx)
				return req
			},
			code: http.StatusBadRequest,
		},
	}
	for _, c := range cases {
		ok := t.Run(c.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/ws", nil)
			req = c.before(req)
			w := httptest.NewRecorder()
			cWS := chats.NewChatWS()
			cWS.WSHandler(w, req)

			if c.code != w.Code {
				t.Fatalf("Want %v\n Get %v", c.code, w.Code)
			}

		})
		if !ok {
			break
		}
	}
}
