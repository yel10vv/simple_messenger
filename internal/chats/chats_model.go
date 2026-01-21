package chats

import "time"

// errors

// frontend
type ChatResp struct {
	ID          string    `json:"id"`
	Username    string    `json:"username"`
	Avatar      string    `json:"avatar"`
	LastMessage string    `json:"last"`
	Me          bool      `json:"me"`
	Time        time.Time `json:"time"`
}

type ChatsListResp struct {
	Chats []*ChatResp `json:"chats"`
}

// backend
type Chat struct {
	ID       string
	Username string
	Avatar   string
	Text     string
	Time     time.Time
	IDSender string
}
