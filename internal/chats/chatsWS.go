package chats

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
	"gitlab.com/Linkimania/Me/internal/auth"
	"gitlab.com/Linkimania/Me/internal/utility"
)

type ChatsWS struct {
	clients map[uint32]*ClientWS
}

func NewChatWS() *ChatsWS {
	return &ChatsWS{
		clients: map[uint32]*ClientWS{},
	}
}

type ClientWS struct {
	Id   uint32
	Conn *websocket.Conn
	Data chan []byte
}

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

type TypeMessage int

const (
	MessageToRecipient TypeMessage = iota + 1
	MessageToSender
	ChatToRecipient
	ChatToSender
)

type MessageWS struct {
	Text        string    `json:"text"`
	IDSender    string    `json:"id_sender"`
	IDRecipient string    `json:"id_recipient"`
	Time        time.Time `json:"time"`
	Me          bool      `json:"me"`
}

type ChatWS struct {
	IDChat   string `json:"id_chat"`
	Username string `json:"username"`
	Avatar   string `json:"avatar"`
}

type ResponceWS struct {
	Message *MessageWS  `json:"message"`
	Chat    *ChatWS     `json:"chat"`
	Type    TypeMessage `json:"type"`
}

func writeMessage(ctx context.Context, clients map[uint32]*ClientWS, client *ClientWS) {
	defer func() {
		_ = client.Conn.Close()
		delete(clients, client.Id)
	}()
	for {
		select {
		case data := <-client.Data:
			err := client.Conn.WriteMessage(websocket.TextMessage, data)
			if err != nil {
				slog.ErrorContext(ctx, fmt.Sprintf("error write message %v", err))
				return
			}
		}
	}
}

func readMessage(ctx context.Context, clients map[uint32]*ClientWS, client *ClientWS) {
	defer func() {
		_ = client.Conn.Close()
		delete(clients, client.Id)
	}()
	for {
		_, _, err := client.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				slog.ErrorContext(ctx, fmt.Sprintf("error read message %v", err))
			}
			break
		}
	}
	slog.InfoContext(ctx, "Client disconnect")
}

func (cWS *ChatsWS) WSHandler(w http.ResponseWriter, r *http.Request) {
	slog.InfoContext(r.Context(), "Start WS connect")

	id, _ := auth.GetIdFromContext(r)
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		slog.ErrorContext(r.Context(), fmt.Sprintf("upgrade %v", err))
		utility.SendError(w, http.StatusUnprocessableEntity, "")
		return
	}
	cWS.clients[id] = &ClientWS{
		Id:   id,
		Conn: conn,
		Data: make(chan []byte),
	}
	slog.InfoContext(r.Context(), "Client connected")
	go readMessage(r.Context(), cWS.clients, cWS.clients[id])
	go writeMessage(r.Context(), cWS.clients, cWS.clients[id])
}

func (cWS *ChatsWS) SendMessageToWS(ctx context.Context, idUser uint32, message *ResponceWS) {
	if client, ok := cWS.clients[idUser]; ok {
		body, err := json.Marshal(message)
		if err != nil {
			slog.ErrorContext(ctx, fmt.Sprintf("send message ws %v:", err),
				slog.Any("message", message),
			)
		}
		client.Data <- body
	}

}
