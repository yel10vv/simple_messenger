//go:build integration

package test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/d4l3k/messagediff"
	"gitlab.com/Linkimania/Me/internal/server"
)

func TestUsers(t *testing.T) {
	pattern := filepath.Join("../web/templates", "*.html")
	tmpl := template.New("test").Delims("[[", "]]")
	tmpl, err := tmpl.ParseGlob(pattern)
	if err != nil {
		t.Fatalf("Create storage: %v", err)
	}
	file, err := os.CreateTemp("", "newImage.jpg")
	if err != nil {
		t.Fatalf("Create file: %v", err)
	}
	defer func() {
		_ = os.Remove(file.Name())
	}()
	var buf bytes.Buffer
	var content string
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
		"EMAIL":    username + "@example.com",
		"PASSWORD": password,
		"USERNAME": username,
		"AVATAR":   "avatar.jpg",

		"EMAIL2":    username + "_second@example.com",
		"USERNAME2": username + "second",
		"AVATAR2":   "avatar.jpg",
	}
	cases := []*ApiTestCase{
		&ApiTestCase{
			Name:   "Register - First User",
			Method: http.MethodPost,
			CreateBody: func() io.Reader {
				return bytes.NewBufferString(fmt.Sprintf(`{"username": "%s", "email": "%s", "password": "%s"}`, tplParams["USERNAME"], tplParams["EMAIL"], tplParams["PASSWORD"]))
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
			Name:   "Register Error - Second User. Exist username",
			Method: http.MethodPost,
			CreateBody: func() io.Reader {
				return bytes.NewBufferString(fmt.Sprintf(`{"username": "%s", "email": "%s", "password": "%s"}`, tplParams["USERNAME"], tplParams["EMAIL"], tplParams["PASSWORD"]))
			},
			ResponseStatus: 409,
			URL:            fmt.Sprintf("%s/api/registration", tplParams["APIURL"]),
			Expected:       nil,
			Before:         nil,
			After:          nil,
		},
		&ApiTestCase{
			Name:   "Register Error - Second User. Exist Email",
			Method: http.MethodPost,
			CreateBody: func() io.Reader {
				return bytes.NewBufferString(fmt.Sprintf(`{"username": "%s", "email": "%s", "password": "%s"}`, tplParams["USERNAME2"], tplParams["EMAIL"], tplParams["PASSWORD"]))
			},
			ResponseStatus: 409,
			URL:            fmt.Sprintf("%s/api/registration", tplParams["APIURL"]),
			Expected:       nil,
			Before:         nil,
			After:          nil,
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
			Name:           "Logout - First User",
			Method:         http.MethodPost,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/logout", tplParams["APIURL"]),
			Token:          "TOKEN1",
			Expected:       nil,
			Before:         nil,
			After: func(r *http.Response, data any) error {
				tplParams["TOKEN1"] = ""
				return nil
			},
		},
		&ApiTestCase{
			Name:   "Sign - First User",
			Method: http.MethodPost,
			CreateBody: func() io.Reader {
				return bytes.NewBufferString(fmt.Sprintf(`{"username": "%s", "password": "%s"}`, tplParams["USERNAME"], tplParams["PASSWORD"]))
			},
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/sign", tplParams["APIURL"]),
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
			Name:           "Get info about self. First User 1",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/profile", tplParams["APIURL"]),
			Expected:       nil,
			templeteExpected: func() []byte {
				bf := &bytes.Buffer{}
				data := map[string]any{
					"Username": tplParams["USERNAME"],
					"Email":    tplParams["EMAIL"],
					"Avatar":   "/api/image/" + tplParams["AVATAR"],
				}
				err := tmpl.ExecuteTemplate(bf, "myProfile.html", data)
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
			Name:           "Get info about self. Second User 1",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/profile", tplParams["APIURL"]),
			Expected:       nil,
			templeteExpected: func() []byte {
				bf := &bytes.Buffer{}
				data := map[string]any{
					"Username": tplParams["USERNAME2"],
					"Email":    tplParams["EMAIL2"],
					"Avatar":   "/api/image/" + tplParams["AVATAR2"],
				}
				err := tmpl.ExecuteTemplate(bf, "myProfile.html", data)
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
			Name:   "Update User. First User change username",
			Method: http.MethodPut,
			CreateBody: func() io.Reader {
				return bytes.NewBufferString(fmt.Sprintf(`{"username":"%v"}`, tplParams["USERNAME"]))
			},
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/profile/username", tplParams["APIURL"]),
			Expected: func() any {
				return &struct {
					User TestUserProfile
				}{
					User: TestUserProfile{
						Username: tplParams["USERNAME"],
					},
				}
			},
			Token: "TOKEN1",
			Before: func() {
				tplParams["USERNAME"] = tplParams["USERNAME"] + "NEW"
			},
			After: nil,
		},
		&ApiTestCase{
			Name:           "Get info about self. First User 2",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/profile", tplParams["APIURL"]),
			Expected:       nil,
			templeteExpected: func() []byte {
				bf := &bytes.Buffer{}
				data := map[string]any{
					"Username": tplParams["USERNAME"],
					"Email":    tplParams["EMAIL"],
					"Avatar":   "/api/image/" + tplParams["AVATAR"],
				}
				err := tmpl.ExecuteTemplate(bf, "myProfile.html", data)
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
			Name:           "Bad Update User. First User change username",
			Method:         http.MethodPut,
			ResponseStatus: 409,
			CreateBody: func() io.Reader {
				return bytes.NewBufferString(fmt.Sprintf(`{"username": "%s"}`, tplParams["USERNAME2"]))
			},
			URL:      fmt.Sprintf("%s/api/profile/username", tplParams["APIURL"]),
			Expected: nil,
			Token:    "TOKEN1",
			Before:   nil,
			After:    nil,
		},
		&ApiTestCase{
			Name:   "Update User. First User change email",
			Method: http.MethodPut,
			CreateBody: func() io.Reader {
				return bytes.NewBufferString(fmt.Sprintf(`{"email":"%v"}`, tplParams["EMAIL"]))
			},
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/profile/email", tplParams["APIURL"]),
			Expected: func() any {
				return &struct {
					User TestUserProfile
				}{
					User: TestUserProfile{
						Email: tplParams["EMAIL"],
					},
				}
			},
			Token: "TOKEN1",
			Before: func() {
				tplParams["EMAIL"] = tplParams["EMAIL"] + "NEW"
			},
			After: nil,
		},
		&ApiTestCase{
			Name:           "Get info about self. First User 3",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/profile", tplParams["APIURL"]),
			Expected:       nil,
			templeteExpected: func() []byte {
				bf := &bytes.Buffer{}
				data := map[string]any{
					"Username": tplParams["USERNAME"],
					"Email":    tplParams["EMAIL"],
					"Avatar":   "/api/image/" + tplParams["AVATAR"],
				}
				err := tmpl.ExecuteTemplate(bf, "myProfile.html", data)
				if err != nil {
					t.Fatal(err)
				}
				return bf.Bytes()
			},
			Token:  "TOKEN1",
			Before: nil,
			After:  nil,
		},
		&ApiTestCase{
			Name:   "Update User. First User change password",
			Method: http.MethodPut,
			CreateBody: func() io.Reader {
				return bytes.NewBufferString(fmt.Sprintf(`{"password":"%v"}`, tplParams["PASSWORD"]))
			},
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/profile/password", tplParams["APIURL"]),
			Expected:       nil,
			Token:          "TOKEN1",
			Before: func() {
				tplParams["PASSWORD"] = tplParams["PASSWORD"] + "NEW"
			},
			After: nil,
		},
		&ApiTestCase{
			Name:           "Logout - First User",
			Method:         http.MethodPost,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/logout", tplParams["APIURL"]),
			Token:          "TOKEN1",
			Expected:       nil,
			Before:         nil,
			After: func(r *http.Response, data any) error {
				tplParams["TOKEN1"] = ""
				return nil
			},
		},
		&ApiTestCase{
			Name:   "Sign - First User 2",
			Method: http.MethodPost,
			CreateBody: func() io.Reader {
				return bytes.NewBufferString(fmt.Sprintf(`{"username": "%s", "password": "%s"}`, tplParams["USERNAME"], tplParams["PASSWORD"]))
			},
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/sign", tplParams["APIURL"]),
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
			Name:           "Delete User. Second User",
			Method:         http.MethodDelete,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/profile", tplParams["APIURL"]),
			Expected:       nil,
			Token:          "TOKEN2",
			Before:         nil,
			After: func(r *http.Response, data any) error {
				tplParams["TOKEN2"] = ""
				return nil
			},
		},
		&ApiTestCase{
			Name:           "Bad Test.Get info about self. Second User",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/profile", tplParams["APIURL"]),
			Token:          "TOKEN2",
			Before:         nil,
			After:          nil,
		},
		&ApiTestCase{
			Name:   "Update User. Error",
			Method: http.MethodPut,
			CreateBody: func() io.Reader {
				return bytes.NewBufferString(fmt.Sprintf(`{"password":"%v"}`, tplParams["PASSWORD2"]))
			},
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/profile/password", tplParams["APIURL"]),
			Expected:       nil,
			Token:          "TOKEN2",
			Before:         nil,
			After:          nil,
		},
		&ApiTestCase{ // ИЗМЕНЕНИЕ АВАТАРА
			Name:   "Update User. First User change avatar",
			Method: http.MethodPost,
			CreateBody: func() io.Reader {
				writer := multipart.NewWriter(&buf)
				part, err := writer.CreateFormFile("image", file.Name())
				if err != nil {
					t.Fatal("Create Form", err)
				}
				if _, err := io.Copy(part, file); err != nil {
					t.Fatal("Copy error", err)
				}
				content = writer.FormDataContentType()
				_ = writer.Close()
				return &buf
			},
			IsImage:        true,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/image", tplParams["APIURL"]),
			Expected:       nil,
			Token:          "TOKEN1",
			Before:         nil,
			After: func(r *http.Response, data any) error {
				user := &struct {
					User TestUserProfile
				}{
					User: TestUserProfile{},
				}
				tmpdata := data.([]byte)
				err := json.Unmarshal(tmpdata, user)
				if err != nil {
					fmt.Println("JSON", err)
					return err
				}
				tplParams["AVATAR"] = user.User.Image
				return nil
			},
		},
		&ApiTestCase{ // ИЗМЕНЕНИЕ АВАТАРА второй раз
			Name:   "Update User. First User change avatar",
			Method: http.MethodPost,
			CreateBody: func() io.Reader {
				writer := multipart.NewWriter(&buf)
				part, err := writer.CreateFormFile("image", file.Name())
				if err != nil {
					t.Fatal("Create Form", err)
				}
				if _, err := io.Copy(part, file); err != nil {
					t.Fatal("Copy error", err)
				}
				content = writer.FormDataContentType()
				_ = writer.Close()
				return &buf
			},
			IsImage:        true,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/image", tplParams["APIURL"]),
			Expected:       nil,
			Token:          "TOKEN1",
			Before:         nil,
			After: func(r *http.Response, data any) error {
				user := &struct {
					User TestUserProfile
				}{
					User: TestUserProfile{},
				}
				tmpdata := data.([]byte)
				err := json.Unmarshal(tmpdata, user)
				if err != nil {
					fmt.Println("JSON", err)
					return err
				}
				tplParams["AVATAR"] = user.User.Image
				return nil
			},
		},
		&ApiTestCase{
			Name:           "Get info about self. First User 4",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/profile", tplParams["APIURL"]),
			Expected:       nil,
			templeteExpected: func() []byte {
				bf := &bytes.Buffer{}
				data := map[string]any{
					"Username": tplParams["USERNAME"],
					"Email":    tplParams["EMAIL"],
					"Avatar":   tplParams["AVATAR"],
				}
				err := tmpl.ExecuteTemplate(bf, "myProfile.html", data)
				if err != nil {
					t.Fatal(err)
				}
				return bf.Bytes()
			},
			Token:  "TOKEN1",
			Before: nil,
			After:  nil,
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
			if c.IsImage {
				req.Header.Set("Content-Type", content)
			}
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

func TestSearchUsers(t *testing.T) {
	pattern := filepath.Join("../web/templates", "*.html")
	tmpl := template.New("test").Delims("[[", "]]")
	tmpl, err := tmpl.ParseGlob(pattern)
	if err != nil {
		t.Fatalf("Create storage: %v", err)
	}
	file, err := os.CreateTemp("", "newImage.jpg")
	if err != nil {
		t.Fatalf("Create file: %v", err)
	}
	defer func() {
		_ = os.Remove(file.Name())
	}()
	var buf bytes.Buffer
	var content string
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var (
		client    = &http.Client{Timeout: 10 * time.Second}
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
		"EMAIL":    username + "@example.com",
		"PASSWORD": password,
		"USERNAME": username,
		"AVATAR":   "/api/image/avatar.jpg",
		"ID1":      "1",

		"EMAIL2":    username + "_second@example.com",
		"USERNAME2": username + "second",
		"AVATAR2":   "/api/image/avatar.jpg",
		"ID2":       "2",
	}
	cases := []*ApiTestCase{
		&ApiTestCase{
			Name:   "Register - First User",
			Method: http.MethodPost,
			CreateBody: func() io.Reader {
				return bytes.NewBufferString(fmt.Sprintf(`{"username": "%s", "email": "%s", "password": "%s"}`, tplParams["USERNAME"], tplParams["EMAIL"], tplParams["PASSWORD"]))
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
		&ApiTestCase{ // ИЗМЕНЕНИЕ АВАТАРА
			Name:   "Update User. Second User change avatar",
			Method: http.MethodPost,
			CreateBody: func() io.Reader {
				writer := multipart.NewWriter(&buf)
				part, err := writer.CreateFormFile("image", file.Name())
				if err != nil {
					t.Fatal("Create Form", err)
				}
				if _, err := io.Copy(part, file); err != nil {
					t.Fatal("Copy error", err)
				}
				content = writer.FormDataContentType()
				_ = writer.Close()
				return &buf
			},
			IsImage:        true,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/image", tplParams["APIURL"]),
			Expected:       nil,
			Token:          "TOKEN2",
			Before:         nil,
			After: func(r *http.Response, data any) error {
				user := &struct {
					User TestUserProfile
				}{
					User: TestUserProfile{},
				}
				tmpdata := data.([]byte)
				err := json.Unmarshal(tmpdata, user)
				if err != nil {
					fmt.Println("JSON", err)
					return err
				}
				tplParams["AVATAR2"] = user.User.Image
				return nil
			},
		},
		&ApiTestCase{
			Name:           "Search info about self. First User",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/profile/%s", tplParams["APIURL"], tplParams["USERNAME"]),
			Expected:       nil,
			templeteExpected: func() []byte {
				bf := &bytes.Buffer{}
				data := map[string]any{
					"Username":       tplParams["USERNAME"],
					"AvatarSearch":   tplParams["AVATAR"],
					"UsernameSearch": tplParams["USERNAME"],
					"IDSearch":       tplParams["ID1"],
				}
				err := tmpl.ExecuteTemplate(bf, "userProfile.html", data)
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
			Name:           "Search info about second user. First User",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/profile/%s", tplParams["APIURL"], tplParams["USERNAME2"]),
			Expected:       nil,
			templeteExpected: func() []byte {
				bf := &bytes.Buffer{}
				data := map[string]any{
					"Username":       tplParams["USERNAME"],
					"AvatarSearch":   tplParams["AVATAR2"],
					"UsernameSearch": tplParams["USERNAME2"],
					"IDSearch":       tplParams["ID2"],
				}
				err := tmpl.ExecuteTemplate(bf, "userProfile.html", data)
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
			Name:           "Search info about first user. Second User",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/profile/%s", tplParams["APIURL"], tplParams["USERNAME"]),
			Expected:       nil,
			templeteExpected: func() []byte {
				bf := &bytes.Buffer{}
				data := map[string]any{
					"Username":       tplParams["USERNAME2"],
					"AvatarSearch":   tplParams["AVATAR"],
					"UsernameSearch": tplParams["USERNAME"],
					"IDSearch":       tplParams["ID1"],
				}
				err := tmpl.ExecuteTemplate(bf, "userProfile.html", data)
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
			Name:           "Search info about undefined user. First User",
			Method:         http.MethodGet,
			ResponseStatus: 404,
			URL:            fmt.Sprintf("%s/profile/%s", tplParams["APIURL"], "myFriend"),
			Expected:       nil,
			templeteExpected: func() []byte {
				bf := &bytes.Buffer{}
				data := map[string]any{
					"Username": tplParams["USERNAME"],
				}
				err := tmpl.ExecuteTemplate(bf, "userProfile404.html", data)
				if err != nil {
					t.Fatalf("%v", err)
				}
				return bf.Bytes()
			},
			Token:  "TOKEN1",
			Before: nil,
			After:  nil,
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
			if c.IsImage {
				req.Header.Set("Content-Type", content)
			}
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

func TestUsersCash(t *testing.T) {
	pattern := filepath.Join("../web/templates", "*.html")
	tmpl := template.New("test").Delims("[[", "]]")
	tmpl, err := tmpl.ParseGlob(pattern)
	if err != nil {
		t.Fatalf("Create storage: %v", err)
	}
	file, err := os.CreateTemp("", "newImage.jpg")
	if err != nil {
		t.Fatalf("Create file: %v", err)
	}
	defer func() {
		_ = os.Remove(file.Name())
	}()
	var buf bytes.Buffer
	var content string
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
		"EMAIL":    username + "@example.com",
		"PASSWORD": password,
		"USERNAME": username,
		"AVATAR":   "avatar.jpg",

		"EMAIL2":    username + "_second@example.com",
		"USERNAME2": username + "second",
		"AVATAR2":   "avatar.jpg",
	}
	cases := []*ApiTestCase{
		&ApiTestCase{
			Name:   "Register - First User",
			Method: http.MethodPost,
			CreateBody: func() io.Reader {
				return bytes.NewBufferString(fmt.Sprintf(`{"username": "%s", "email": "%s", "password": "%s"}`, tplParams["USERNAME"], tplParams["EMAIL"], tplParams["PASSWORD"]))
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
			Name:           "Get info about self. First User 1",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/profile", tplParams["APIURL"]),
			Expected:       nil,
			templeteExpected: func() []byte {
				bf := &bytes.Buffer{}
				data := map[string]any{
					"Username": tplParams["USERNAME"],
					"Email":    tplParams["EMAIL"],
					"Avatar":   "/api/image/" + tplParams["AVATAR"],
				}
				err := tmpl.ExecuteTemplate(bf, "myProfile.html", data)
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
			Name:           "Get info about self CASH. First User 1",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/profile", tplParams["APIURL"]),
			Expected:       nil,
			templeteExpected: func() []byte {
				bf := &bytes.Buffer{}
				data := map[string]any{
					"Username": tplParams["USERNAME"],
					"Email":    tplParams["EMAIL"],
					"Avatar":   "/api/image/" + tplParams["AVATAR"],
				}
				err := tmpl.ExecuteTemplate(bf, "myProfile.html", data)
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
			Name:   "Update User. First User change username",
			Method: http.MethodPut,
			CreateBody: func() io.Reader {
				return bytes.NewBufferString(fmt.Sprintf(`{"username":"%v"}`, tplParams["USERNAME"]))
			},
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/profile/username", tplParams["APIURL"]),
			Expected: func() any {
				return &struct {
					User TestUserProfile
				}{
					User: TestUserProfile{
						Username: tplParams["USERNAME"],
					},
				}
			},
			Token: "TOKEN1",
			Before: func() {
				tplParams["USERNAME"] = tplParams["USERNAME"] + "NEW"
			},
			After: nil,
		},
		&ApiTestCase{
			Name:           "Get info about self. First User 2",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/profile", tplParams["APIURL"]),
			Expected:       nil,
			templeteExpected: func() []byte {
				bf := &bytes.Buffer{}
				data := map[string]any{
					"Username": tplParams["USERNAME"],
					"Email":    tplParams["EMAIL"],
					"Avatar":   "/api/image/" + tplParams["AVATAR"],
				}
				err := tmpl.ExecuteTemplate(bf, "myProfile.html", data)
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
			Name:           "Get info about self CASH. First User 2",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/profile", tplParams["APIURL"]),
			Expected:       nil,
			templeteExpected: func() []byte {
				bf := &bytes.Buffer{}
				data := map[string]any{
					"Username": tplParams["USERNAME"],
					"Email":    tplParams["EMAIL"],
					"Avatar":   "/api/image/" + tplParams["AVATAR"],
				}
				err := tmpl.ExecuteTemplate(bf, "myProfile.html", data)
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
			Name:   "Update User. First User change email",
			Method: http.MethodPut,
			CreateBody: func() io.Reader {
				return bytes.NewBufferString(fmt.Sprintf(`{"email":"%v"}`, tplParams["EMAIL"]))
			},
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/profile/email", tplParams["APIURL"]),
			Expected: func() any {
				return &struct {
					User TestUserProfile
				}{
					User: TestUserProfile{
						Email: tplParams["EMAIL"],
					},
				}
			},
			Token: "TOKEN1",
			Before: func() {
				tplParams["EMAIL"] = tplParams["EMAIL"] + "NEW"
			},
			After: nil,
		},
		&ApiTestCase{
			Name:           "Get info about self. First User 3",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/profile", tplParams["APIURL"]),
			Expected:       nil,
			templeteExpected: func() []byte {
				bf := &bytes.Buffer{}
				data := map[string]any{
					"Username": tplParams["USERNAME"],
					"Email":    tplParams["EMAIL"],
					"Avatar":   "/api/image/" + tplParams["AVATAR"],
				}
				err := tmpl.ExecuteTemplate(bf, "myProfile.html", data)
				if err != nil {
					t.Fatal(err)
				}
				return bf.Bytes()
			},
			Token:  "TOKEN1",
			Before: nil,
			After:  nil,
		},
		&ApiTestCase{
			Name:           "Get info about self CASH. First User 3",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/profile", tplParams["APIURL"]),
			Expected:       nil,
			templeteExpected: func() []byte {
				bf := &bytes.Buffer{}
				data := map[string]any{
					"Username": tplParams["USERNAME"],
					"Email":    tplParams["EMAIL"],
					"Avatar":   "/api/image/" + tplParams["AVATAR"],
				}
				err := tmpl.ExecuteTemplate(bf, "myProfile.html", data)
				if err != nil {
					t.Fatal(err)
				}
				return bf.Bytes()
			},
			Token:  "TOKEN1",
			Before: nil,
			After:  nil,
		},
		&ApiTestCase{ // ИЗМЕНЕНИЕ АВАТАРА
			Name:   "Update User. First User change avatar",
			Method: http.MethodPost,
			CreateBody: func() io.Reader {
				writer := multipart.NewWriter(&buf)
				part, err := writer.CreateFormFile("image", file.Name())
				if err != nil {
					t.Fatal("Create Form", err)
				}
				if _, err := io.Copy(part, file); err != nil {
					t.Fatal("Copy error", err)
				}
				content = writer.FormDataContentType()
				_ = writer.Close()
				return &buf
			},
			IsImage:        true,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/image", tplParams["APIURL"]),
			Expected:       nil,
			Token:          "TOKEN1",
			Before:         nil,
			After: func(r *http.Response, data any) error {
				user := &struct {
					User TestUserProfile
				}{
					User: TestUserProfile{},
				}
				tmpdata := data.([]byte)
				err := json.Unmarshal(tmpdata, user)
				if err != nil {
					fmt.Println("JSON", err)
					return err
				}
				tplParams["AVATAR"] = user.User.Image
				return nil
			},
		},
		&ApiTestCase{
			Name:           "Get info about self. First User 4",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/profile", tplParams["APIURL"]),
			Expected:       nil,
			templeteExpected: func() []byte {
				bf := &bytes.Buffer{}
				data := map[string]any{
					"Username": tplParams["USERNAME"],
					"Email":    tplParams["EMAIL"],
					"Avatar":   tplParams["AVATAR"],
				}
				err := tmpl.ExecuteTemplate(bf, "myProfile.html", data)
				if err != nil {
					t.Fatal(err)
				}
				return bf.Bytes()
			},
			Token:  "TOKEN1",
			Before: nil,
			After:  nil,
		},
		&ApiTestCase{
			Name:           "Get info about self CASH. First User 4",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/profile", tplParams["APIURL"]),
			Expected:       nil,
			templeteExpected: func() []byte {
				bf := &bytes.Buffer{}
				data := map[string]any{
					"Username": tplParams["USERNAME"],
					"Email":    tplParams["EMAIL"],
					"Avatar":   tplParams["AVATAR"],
				}
				err := tmpl.ExecuteTemplate(bf, "myProfile.html", data)
				if err != nil {
					t.Fatal(err)
				}
				return bf.Bytes()
			},
			Token:  "TOKEN1",
			Before: nil,
			After:  nil,
		},
		&ApiTestCase{
			Name:           "Delete User. First User",
			Method:         http.MethodDelete,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/api/profile", tplParams["APIURL"]),
			Expected:       nil,
			Token:          "TOKEN1",
			Before:         nil,
			After: func(r *http.Response, data any) error {
				tplParams["TOKEN1"] = ""
				return nil
			},
		},
		&ApiTestCase{
			Name:           "Bad Test.Get info about self. First User",
			Method:         http.MethodGet,
			ResponseStatus: 200,
			URL:            fmt.Sprintf("%s/profile", tplParams["APIURL"]),
			Token:          "TOKEN1",
			Before:         nil,
			After:          nil,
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
			if c.IsImage {
				req.Header.Set("Content-Type", content)
			}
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
