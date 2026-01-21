package test

import (
	"io"
	"net/http"
	"reflect"
	"time"
)

func WeirdMagicClone(in interface{}) interface{} {
	return reflect.New(reflect.TypeOf(in).Elem()).Interface()
}

func GetCoockie(coockies []*http.Cookie, name string) *http.Cookie {
	for _, c := range coockies {
		if c.Name == name {
			return c
		}
	}
	return nil
}

type TestUserProfile struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Image    string `json:"image"`
}

type TestChatsResp struct {
	ID          string    `json:"id"`
	Username    string    `json:"username"`
	Avatar      string    `json:"avatar"`
	LastMessage string    `json:"last"`
	Me          bool      `json:"me"`
	Time        time.Time `json:"time" testdiff:"ignore"`
}

type TestMessageResp struct {
	Text string    `json:"text"`
	Me   bool      `json:"me"`
	Time time.Time `json:"time" testdiff:"ignore"`
}

type TestMeesageListResp struct {
	ID       string            `json:"id"`
	Username string            `json:"username"`
	Avatar   string            `json:"avatar"`
	Messages []TestMessageResp `json:"messages"`
}

type MessageScript struct {
	Text string
	Who  int
}

type ApiTestCase struct {
	Name             string
	BodyRaw          io.Reader
	Token            string
	Method           string
	ResponseStatus   int
	URL              string
	Expected         any
	Before           func()
	After            func(*http.Response, any) error
	templeteExpected any
	CreateBody       func() io.Reader
	IsImage          bool
}
