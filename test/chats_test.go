//go:build integration

package test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/d4l3k/messagediff"
	"gitlab.com/Linkimania/Me/internal/server"
)

func TestChats(t *testing.T) {
	pattern := filepath.Join("../web/templates", "*.html")
	tmpl := template.New("test").Delims("[[", "]]")
	tmpl, err := tmpl.ParseGlob(pattern)
	if err != nil {
		t.Fatalf("Create storage: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var (
		client = &http.Client{Timeout: 10 * time.Second}

		app       = server.NewServer(ctx, "testMessenger", "../configs", "../")
		tokenName = "session"

		ts = httptest.NewServer(app.Mux)

		apiurl   = ts.URL
		username = "Vasya"
		password = "Qwerty12@"
	)
	defer app.Clear()
	tplParams := map[string]string{
		"APIURL":   apiurl,
		"PASSWORD": password,

		"USERNAME1": username,
		"EMAIL1":    username + "@example.com",
		"AVATAR1":   "avatar.jpg",
		"ID1":       "1",

		"USERNAME2": username + "second",
		"EMAIL2":    username + "_second@example.com",
		"AVATAR2":   "avatar.jpg",
		"ID2":       "2",

		"USERNAME3": username + "third",
		"EMAIL3":    username + "_third@example.com",
		"AVATAR3":   "avatar.jpg",
		"ID3":       "3",
	}
	tplMessages := map[string][]*MessageScript{
		"Chat1To2": []*MessageScript{
			&MessageScript{
				Text: "Hello",
				Who:  1,
			},
			&MessageScript{
				Text: "I like pizza",
				Who:  1,
			},
			&MessageScript{
				Text: "Hi. Me Too",
				Who:  2,
			},
		},
		"Chat1To3": []*MessageScript{
			&MessageScript{
				Text: "Hi",
				Who:  3,
			},
			&MessageScript{
				Text: "Yes?",
				Who:  1,
			},
		},
	}
	cases := []*ApiTestCase{
		&ApiTestCase{
			Name:   "Register - First User",
			Method: http.MethodPost,
			CreateBody: func() io.Reader {
				return bytes.NewBufferString(fmt.Sprintf(`{"username": "%s", "email": "%s", "password": "%s"}`, tplParams["USERNAME1"], tplParams["EMAIL1"], tplParams["PASSWORD"]))
			},
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/registration", tplParams["APIURL"]),
			Expected:       nil,
			Before:         nil,
			After: func(r *http.Response, data any) error {
				coockie := GetCoockie(r.Cookies(), tokenName)
				if coockie == nil {
					t.Fatalf("Not coockie")
				}
				tplParams["TOKEN1"] = coockie.Value
				return nil
			},
		},
		&ApiTestCase{
			Name:   "Register - Second User",
			Method: http.MethodPost,
			CreateBody: func() io.Reader {
				return bytes.NewBufferString(fmt.Sprintf(`{"username": "%s", "email": "%s", "password": "%s"}`, tplParams["USERNAME2"], tplParams["EMAIL2"], tplParams["PASSWORD"]))
			},
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/registration", tplParams["APIURL"]),
			Expected:       nil,
			Before:         nil,
			After: func(r *http.Response, data any) error {
				coockie := GetCoockie(r.Cookies(), tokenName)
				if coockie == nil {
					t.Fatalf("Not coockie")
				}
				tplParams["TOKEN2"] = coockie.Value
				return nil
			},
		},
		&ApiTestCase{
			Name:   "Register - Third User",
			Method: http.MethodPost,
			CreateBody: func() io.Reader {
				return bytes.NewBufferString(fmt.Sprintf(`{"username": "%s", "email": "%s", "password": "%s"}`, tplParams["USERNAME3"], tplParams["EMAIL3"], tplParams["PASSWORD"]))
			},
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/registration", tplParams["APIURL"]),
			Expected:       nil,
			Before:         nil,
			After: func(r *http.Response, data any) error {
				coockie := GetCoockie(r.Cookies(), tokenName)
				if coockie == nil {
					t.Fatalf("Not coockie")
				}
				tplParams["TOKEN3"] = coockie.Value
				return nil
			},
		},
		&ApiTestCase{
			Name:           "Get page chats. First User 1",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/chats", tplParams["APIURL"]),
			Expected:       nil,
			templeteExpected: func() []byte {
				bf := &bytes.Buffer{}
				data := map[string]any{
					"Username": tplParams["USERNAME1"],
				}
				err := tmpl.ExecuteTemplate(bf, "chats.html", data)
				if err != nil {
					t.Fatalf("%v", err)
				}
				return bf.Bytes()
			},
			Token:  "TOKEN1",
			Before: nil,
			After:  nil,
		},
		&ApiTestCase{
			Name:           "Get page chats. Second User 1",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/chats", tplParams["APIURL"]),
			Expected:       nil,
			templeteExpected: func() []byte {
				bf := &bytes.Buffer{}
				data := map[string]any{
					"Username": tplParams["USERNAME2"],
				}
				err := tmpl.ExecuteTemplate(bf, "chats.html", data)
				if err != nil {
					t.Fatalf("%v", err)
				}
				return bf.Bytes()
			},
			Token:  "TOKEN2",
			Before: nil,
			After:  nil,
		},
		&ApiTestCase{
			Name:           "Get page chats. Third User 1",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/chats", tplParams["APIURL"]),
			Expected:       nil,
			templeteExpected: func() []byte {
				bf := &bytes.Buffer{}
				data := map[string]any{
					"Username": tplParams["USERNAME3"],
				}
				err := tmpl.ExecuteTemplate(bf, "chats.html", data)
				if err != nil {
					t.Fatalf("%v", err)
				}
				return bf.Bytes()
			},
			Token:  "TOKEN3",
			Before: nil,
			After:  nil,
		},
		&ApiTestCase{
			Name:           "Get list chats. first User 1",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/chats/list", tplParams["APIURL"]),
			Expected: func() any {
				return &struct {
					Chats []*TestChatsResp
				}{
					Chats: []*TestChatsResp{},
				}
			},
			templeteExpected: nil,
			Token:            "TOKEN1",
			Before:           nil,
			After:            nil,
		},
		&ApiTestCase{
			Name:           "Get list chats. second User 1",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/chats/list", tplParams["APIURL"]),
			Expected: func() any {
				return &struct {
					Chats []*TestChatsResp
				}{
					Chats: []*TestChatsResp{},
				}
			},
			templeteExpected: nil,
			Token:            "TOKEN2",
			Before:           nil,
			After:            nil,
		},
		&ApiTestCase{
			Name:           "Get list chats. third User 1",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/chats/list", tplParams["APIURL"]),
			Expected: func() any {
				return &struct {
					Chats []*TestChatsResp
				}{
					Chats: []*TestChatsResp{},
				}
			},
			templeteExpected: nil,
			Token:            "TOKEN3",
			Before:           nil,
			After:            nil,
		},
		&ApiTestCase{
			Name:           "Get list messages for user 2. first User 1",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/chats/id%v/messages", tplParams["APIURL"], tplParams["ID2"]),
			Expected: func() any {
				return &TestMeesageListResp{
					Messages: make([]TestMessageResp, 0),
					ID:       tplParams["ID2"],
					Avatar:   tplParams["AVATAR2"],
					Username: tplParams["USERNAME2"],
				}
			},
			templeteExpected: nil,
			Token:            "TOKEN1",
			Before:           nil,
			After:            nil,
		},
		&ApiTestCase{
			Name:           "Get list messages for user 3. first User 1",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/chats/id%v/messages", tplParams["APIURL"], tplParams["ID3"]),
			Expected: func() any {
				return &TestMeesageListResp{
					Messages: make([]TestMessageResp, 0),
					ID:       tplParams["ID3"],
					Avatar:   tplParams["AVATAR3"],
					Username: tplParams["USERNAME3"],
				}
			},
			templeteExpected: nil,
			Token:            "TOKEN1",
			Before:           nil,
			After:            nil,
		},
		&ApiTestCase{
			Name:           "Send message for user 2. first User 1",
			Method:         http.MethodPost,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/chats/id%v/message", tplParams["APIURL"], tplParams["ID2"]),
			CreateBody: func() io.Reader {
				return bytes.NewBufferString(fmt.Sprintf(`{"message":{"text":"%v"}}`, tplMessages["Chat1To2"][0].Text))
			},
			Expected:         nil,
			templeteExpected: nil,
			Token:            "TOKEN1",
			Before:           nil,
			After:            nil,
		},
		&ApiTestCase{
			Name:           "Send message for user 1. third User 1",
			Method:         http.MethodPost,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/chats/id%v/message", tplParams["APIURL"], tplParams["ID1"]),
			CreateBody: func() io.Reader {
				return bytes.NewBufferString(fmt.Sprintf(`{"message":{"text":"%v"}}`, tplMessages["Chat1To3"][0].Text))
			},
			Expected:         nil,
			templeteExpected: nil,
			Token:            "TOKEN3",
			Before:           nil,
			After:            nil,
		},
		&ApiTestCase{
			Name:           "Get list chats. first User 2",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/chats/list", tplParams["APIURL"]),
			Expected: func() any {
				idUser3, err := strconv.Atoi(tplParams["ID3"])
				if err != nil {
					t.Fatal(err)
				}
				idUser2, err := strconv.Atoi(tplParams["ID2"])
				if err != nil {
					t.Fatal(err)
				}
				return &struct {
					Chats []TestChatsResp
				}{
					Chats: []TestChatsResp{
						TestChatsResp{
							ID:          tplParams["ID2"],
							Username:    tplParams["USERNAME2"],
							Avatar:      tplParams["AVATAR2"],
							LastMessage: tplMessages["Chat1To2"][0].Text,
							Me:          !(tplMessages["Chat1To2"][0].Who == idUser2),
						},
						TestChatsResp{
							ID:          tplParams["ID3"],
							Username:    tplParams["USERNAME3"],
							Avatar:      tplParams["AVATAR3"],
							LastMessage: tplMessages["Chat1To3"][0].Text,
							Me:          !(tplMessages["Chat1To3"][0].Who == idUser3),
						},
					},
				}
			},
			templeteExpected: nil,
			Token:            "TOKEN1",
			Before:           nil,
			After:            nil,
		},
		&ApiTestCase{
			Name:           "Get list chats. second User 2",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/chats/list", tplParams["APIURL"]),
			Expected: func() any {
				idUser1, err := strconv.Atoi(tplParams["ID1"])
				if err != nil {
					t.Fatal(err)
				}
				return &struct {
					Chats []TestChatsResp
				}{
					Chats: []TestChatsResp{

						TestChatsResp{
							ID:          tplParams["ID1"],
							Username:    tplParams["USERNAME1"],
							Avatar:      tplParams["AVATAR1"],
							LastMessage: tplMessages["Chat1To2"][0].Text,
							Me:          !(tplMessages["Chat1To2"][0].Who == idUser1),
						},
					},
				}
			},
			templeteExpected: nil,
			Token:            "TOKEN2",
			Before:           nil,
			After:            nil,
		},
		&ApiTestCase{
			Name:           "Get list chats. third User 2",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/chats/list", tplParams["APIURL"]),
			Expected: func() any {
				idUser1, err := strconv.Atoi(tplParams["ID1"])
				if err != nil {
					t.Fatal(err)
				}
				return &struct {
					Chats []TestChatsResp
				}{
					Chats: []TestChatsResp{
						TestChatsResp{
							ID:          tplParams["ID1"],
							Username:    tplParams["USERNAME1"],
							Avatar:      tplParams["AVATAR1"],
							LastMessage: tplMessages["Chat1To3"][0].Text,
							Me:          !(tplMessages["Chat1To3"][0].Who == idUser1),
						},
					},
				}
			},
			templeteExpected: nil,
			Token:            "TOKEN3",
			Before:           nil,
			After:            nil,
		},
		&ApiTestCase{
			Name:           "Get list messages for user 2. first User 2",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/chats/id%v/messages", tplParams["APIURL"], tplParams["ID2"]),
			Expected: func() any {
				idUser, err := strconv.Atoi(tplParams["ID2"])
				if err != nil {
					t.Fatalf("Get list messages for user 2. first User 2: %v", err)
				}
				return &TestMeesageListResp{
					Messages: []TestMessageResp{
						TestMessageResp{
							Me:   !(idUser == tplMessages["Chat1To2"][0].Who),
							Text: tplMessages["Chat1To2"][0].Text,
						},
					},
					ID:       tplParams["ID2"],
					Avatar:   tplParams["AVATAR2"],
					Username: tplParams["USERNAME2"],
				}
			},
			templeteExpected: nil,
			Token:            "TOKEN1",
			Before:           nil,
			After:            nil,
		},
		&ApiTestCase{
			Name:           "Get list messages for user 3. first User 2",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/chats/id%v/messages", tplParams["APIURL"], tplParams["ID3"]),
			Expected: func() any {
				idUser, err := strconv.Atoi(tplParams["ID3"])
				if err != nil {
					t.Fatalf("Get list messages for user 3. first User 2: %v", err)
				}
				return &TestMeesageListResp{
					Messages: []TestMessageResp{
						TestMessageResp{
							Me:   !(idUser == tplMessages["Chat1To3"][0].Who),
							Text: tplMessages["Chat1To3"][0].Text,
						},
					},
					ID:       tplParams["ID3"],
					Avatar:   tplParams["AVATAR3"],
					Username: tplParams["USERNAME3"],
				}
			},
			templeteExpected: nil,
			Token:            "TOKEN1",
			Before:           nil,
			After:            nil,
		},
		&ApiTestCase{
			Name:           "Send message for user 2. first User 2",
			Method:         http.MethodPost,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/chats/id%v/message", tplParams["APIURL"], tplParams["ID2"]),
			CreateBody: func() io.Reader {
				return bytes.NewBufferString(fmt.Sprintf(`{"message":{"text":"%v"}}`, tplMessages["Chat1To2"][1].Text))
			},
			Expected:         nil,
			templeteExpected: nil,
			Token:            "TOKEN1",
			Before:           nil,
			After:            nil,
		},
		&ApiTestCase{
			Name:           "Send message for user 3. first User 1",
			Method:         http.MethodPost,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/chats/id%v/message", tplParams["APIURL"], tplParams["ID3"]),
			CreateBody: func() io.Reader {
				return bytes.NewBufferString(fmt.Sprintf(`{"message":{"text":"%v"}}`, tplMessages["Chat1To3"][1].Text))
			},
			Expected:         nil,
			templeteExpected: nil,
			Token:            "TOKEN1",
			Before:           nil,
			After:            nil,
		},
		&ApiTestCase{
			Name:           "Send message for user 1. second User 2",
			Method:         http.MethodPost,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/chats/id%v/message", tplParams["APIURL"], tplParams["ID1"]),
			CreateBody: func() io.Reader {
				return bytes.NewBufferString(fmt.Sprintf(`{"message":{"text":"%v"}}`, tplMessages["Chat1To2"][2].Text))
			},
			Expected:         nil,
			templeteExpected: nil,
			Token:            "TOKEN2",
			Before:           nil,
			After:            nil,
		},
		&ApiTestCase{
			Name:           "Get list chats. first User 3",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/chats/list", tplParams["APIURL"]),
			Expected: func() any {
				idUser3, err := strconv.Atoi(tplParams["ID3"])
				if err != nil {
					t.Fatal(err)
				}
				idUser2, err := strconv.Atoi(tplParams["ID2"])
				if err != nil {
					t.Fatal(err)
				}
				idLast3 := len(tplMessages["Chat1To3"]) - 1
				idLast2 := len(tplMessages["Chat1To2"]) - 1
				return &struct {
					Chats []TestChatsResp
				}{
					Chats: []TestChatsResp{
						TestChatsResp{
							ID:          tplParams["ID3"],
							Username:    tplParams["USERNAME3"],
							Avatar:      tplParams["AVATAR3"],
							LastMessage: tplMessages["Chat1To3"][idLast3].Text,
							Me:          !(tplMessages["Chat1To3"][idLast3].Who == idUser3),
						},
						TestChatsResp{
							ID:          tplParams["ID2"],
							Username:    tplParams["USERNAME2"],
							Avatar:      tplParams["AVATAR2"],
							LastMessage: tplMessages["Chat1To2"][idLast2].Text,
							Me:          !(tplMessages["Chat1To2"][idLast2].Who == idUser2),
						},
					},
				}
			},
			templeteExpected: nil,
			Token:            "TOKEN1",
			Before:           nil,
			After:            nil,
		},
		&ApiTestCase{
			Name:           "Get list chats. second User 3",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/chats/list", tplParams["APIURL"]),
			Expected: func() any {
				idUser1, err := strconv.Atoi(tplParams["ID1"])
				if err != nil {
					t.Fatal(err)
				}
				idLast1 := len(tplMessages["Chat1To2"]) - 1
				return &struct {
					Chats []TestChatsResp
				}{
					Chats: []TestChatsResp{
						TestChatsResp{
							ID:          tplParams["ID1"],
							Username:    tplParams["USERNAME1"],
							Avatar:      tplParams["AVATAR1"],
							LastMessage: tplMessages["Chat1To2"][idLast1].Text,
							Me:          !(tplMessages["Chat1To2"][idLast1].Who == idUser1),
						},
					},
				}
			},
			templeteExpected: nil,
			Token:            "TOKEN2",
			Before:           nil,
			After:            nil,
		},
		&ApiTestCase{
			Name:           "Get list chats. third User 3",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/chats/list", tplParams["APIURL"]),
			Expected: func() any {
				idUser1, err := strconv.Atoi(tplParams["ID1"])
				if err != nil {
					t.Fatal(err)
				}
				idLast1 := len(tplMessages["Chat1To3"]) - 1
				return &struct {
					Chats []TestChatsResp
				}{
					Chats: []TestChatsResp{
						TestChatsResp{
							ID:          tplParams["ID1"],
							Username:    tplParams["USERNAME1"],
							Avatar:      tplParams["AVATAR1"],
							LastMessage: tplMessages["Chat1To3"][idLast1].Text,
							Me:          !(tplMessages["Chat1To3"][idLast1].Who == idUser1),
						},
					},
				}
			},
			templeteExpected: nil,
			Token:            "TOKEN3",
			Before:           nil,
			After:            nil,
		},
		&ApiTestCase{
			Name:           "Get list messages for user 2. first User 3",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/chats/id%v/messages", tplParams["APIURL"], tplParams["ID2"]),
			Expected: func() any {
				idUser, err := strconv.Atoi(tplParams["ID2"])
				if err != nil {
					t.Fatalf("Get list messages for user 2. first User 3: %v", err)
				}
				messages := make([]TestMessageResp, len(tplMessages["Chat1To2"]))
				for i := range tplMessages["Chat1To2"] {
					messages[i].Text = tplMessages["Chat1To2"][i].Text
					messages[i].Me = !(tplMessages["Chat1To2"][i].Who == idUser)
				}
				return &TestMeesageListResp{
					Messages: messages,
					ID:       tplParams["ID2"],
					Avatar:   tplParams["AVATAR2"],
					Username: tplParams["USERNAME2"],
				}
			},
			templeteExpected: nil,
			Token:            "TOKEN1",
			Before:           nil,
			After:            nil,
		},
		&ApiTestCase{
			Name:           "Get list messages for user 3. first User 3",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/chats/id%v/messages", tplParams["APIURL"], tplParams["ID3"]),
			Expected: func() any {
				idUser, err := strconv.Atoi(tplParams["ID3"])
				if err != nil {
					t.Fatalf("Get list messages for user 2. first User 3: %v", err)
				}
				messages := make([]TestMessageResp, len(tplMessages["Chat1To3"]))
				for i := range tplMessages["Chat1To3"] {
					messages[i].Text = tplMessages["Chat1To3"][i].Text
					messages[i].Me = !(tplMessages["Chat1To3"][i].Who == idUser)
				}
				return &TestMeesageListResp{
					Messages: messages,
					ID:       tplParams["ID3"],
					Avatar:   tplParams["AVATAR3"],
					Username: tplParams["USERNAME3"],
				}
			},
			templeteExpected: nil,
			Token:            "TOKEN1",
			Before:           nil,
			After:            nil,
		},
		&ApiTestCase{
			Name:           "Get list messages for user 1. secind User 3",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/chats/id%v/messages", tplParams["APIURL"], tplParams["ID1"]),
			Expected: func() any {
				idUser, err := strconv.Atoi(tplParams["ID1"])
				if err != nil {
					t.Fatalf("Get list messages for user 2. first User 3: %v", err)
				}
				messages := make([]TestMessageResp, len(tplMessages["Chat1To2"]))
				for i := range tplMessages["Chat1To2"] {
					messages[i].Text = tplMessages["Chat1To2"][i].Text
					messages[i].Me = !(tplMessages["Chat1To2"][i].Who == idUser)
				}
				return &TestMeesageListResp{
					Messages: messages,
					ID:       tplParams["ID1"],
					Avatar:   tplParams["AVATAR1"],
					Username: tplParams["USERNAME1"],
				}
			},
			templeteExpected: nil,
			Token:            "TOKEN2",
			Before:           nil,
			After:            nil,
		},
		&ApiTestCase{
			Name:           "Get list messages for user 1. third User 3",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/chats/id%v/messages", tplParams["APIURL"], tplParams["ID1"]),
			Expected: func() any {
				idUser, err := strconv.Atoi(tplParams["ID1"])
				if err != nil {
					t.Fatalf("Get list messages for user 2. first User 3: %v", err)
				}
				messages := make([]TestMessageResp, len(tplMessages["Chat1To3"]))
				for i := range tplMessages["Chat1To3"] {
					messages[i].Text = tplMessages["Chat1To3"][i].Text
					messages[i].Me = !(tplMessages["Chat1To3"][i].Who == idUser)
				}
				return &TestMeesageListResp{
					Messages: messages,
					ID:       tplParams["ID1"],
					Avatar:   tplParams["AVATAR1"],
					Username: tplParams["USERNAME1"],
				}
			},
			templeteExpected: nil,
			Token:            "TOKEN3",
			Before:           nil,
			After:            nil,
		},
	}
	for _, c := range cases {
		ok := t.Run(c.Name, func(t *testing.T) {
			if c.Before != nil {
				c.Before()
			}
			if c.CreateBody != nil {
				c.BodyRaw = c.CreateBody()
			}
			if c.Expected != nil {
				c.Expected = c.Expected.(func() interface{})()
			}
			req, _ := http.NewRequest(c.Method, c.URL, c.BodyRaw)
			req.Header.Add("X-Requested-With", "XMLHttpRequest")
			req.Header.Add("Content-Type", "application/json")
			if c.Token != "" {
				req.AddCookie(&http.Cookie{
					Name:  tokenName,
					Value: tplParams[c.Token],
				})
			}

			resp, err := client.Do(req)
			if err != nil {
				t.Fatalf("request error: %v", err)
			}
			defer func() {
				_ = resp.Body.Close()
			}()

			respBody, err := io.ReadAll(resp.Body)
			if err != nil {
				t.Fatalf("request error: %v", err)
			}

			if c.ResponseStatus != resp.StatusCode {
				t.Fatalf("bad status code, want: %v, have:%v", c.ResponseStatus, resp.StatusCode)
			}

			if c.templeteExpected != nil {
				want := c.templeteExpected.(func() []byte)()
				if !bytes.Equal(want, respBody) {
					t.Fatalf("Want %v\nGot %v\n", string(want), string(respBody))
				}
			}

			if c.Expected != nil {
				got := WeirdMagicClone(c.Expected)
				err = json.Unmarshal(respBody, got)
				if err != nil {
					t.Fatalf("cant unmarshal resp: %s, body: %s", err, respBody)
				}

				diff, equal := messagediff.PrettyDiff(c.Expected, got)
				if !equal {
					t.Fatalf("\033[1;31mresults not match\033[0m\n \033[1;35mbody\033[0m: %s\n\033[1;32mwant\033[0m %#v\n\033[1;34mgot\033[0m %#v\n\033[1;33mdiff\033[0m:\n%s", respBody, c.Expected, got, diff)
				}
			}

			if c.After != nil {
				err = c.After(resp, respBody)
				if err != nil {
					t.Fatalf("after func failed %s", err)
				}
			}
		})
		if !ok {
			break
		}
	}
}
