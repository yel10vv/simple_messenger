package chats

import "time"

// errors

// frontend
type MessageResp struct {
	Text string    `json:"text"`
	Me   bool      `json:"me"`
	Time time.Time `json:"time"`
}

type MessageListResp struct {
	ID       string         `json:"id"`
	Username string         `json:"username"`
	Avatar   string         `json:"avatar"`
	Messages []*MessageResp `json:"messages"`
}

type MessageRequest struct {
	Text string `json:"text"`
}

type MessagePostRequest struct {
	Mesage *MessageRequest `json:"message"`
}

// backend
type Message struct {
	Text     string
	Time     time.Time
	IDSender uint32
}
