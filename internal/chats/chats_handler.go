package chats

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"gitlab.com/Linkimania/Me/internal/auth"
	"gitlab.com/Linkimania/Me/internal/logger"
	"gitlab.com/Linkimania/Me/internal/users"

	"gitlab.com/Linkimania/Me/internal/utility"
)

type ChatUC interface {
	Profile(ctx context.Context, id uint32) (*users.User, error)
	ListChats(ctx context.Context, id uint32) ([]*Chat, error)
	ListMessages(ctx context.Context, id, idRecipient uint32) ([]*Message, *users.User, error)
	SendMessage(ctx context.Context, id, idRecipient uint32, text string) error
}

type ChatTS interface {
	Render(ctx context.Context, w http.ResponseWriter, tmplName string, data map[string]any)
}

type ChatHanlder struct {
	uc ChatUC
	tS ChatTS
}

func NewChatHanlder(uc ChatUC, tS ChatTS) *ChatHanlder {
	return &ChatHanlder{
		uc: uc,
		tS: tS,
	}
}

func (ch *ChatHanlder) GetPageChats(w http.ResponseWriter, r *http.Request) {
	loggerHandler := slog.With(slog.String("url", r.URL.Path))
	loggerHandler.InfoContext(r.Context(), "Start GetPageChats")

	id, _ := auth.GetIdFromContext(r)
	user, err := ch.uc.Profile(r.Context(), id)
	if err != nil {
		loggerHandler.ErrorContext(logger.ErrorCtx(r.Context(), err), "Error get page chats: "+err.Error())
		utility.SendError(w, http.StatusInternalServerError, "")
		return
	}
	data := make(map[string]any)
	data["Username"] = user.Username
	ch.tS.Render(r.Context(), w, "chats.html", data)
}

func (ch *ChatHanlder) GetListChats(w http.ResponseWriter, r *http.Request) {
	loggerHandler := slog.With(slog.String("url", r.URL.Path))
	loggerHandler.InfoContext(r.Context(), "Start GetListChats")

	id, _ := auth.GetIdFromContext(r)
	chats, err := ch.uc.ListChats(r.Context(), id)
	if err != nil {
		loggerHandler.ErrorContext(logger.ErrorCtx(r.Context(), err), "Error get list chats: "+err.Error())
		utility.SendError(w, http.StatusUnprocessableEntity, "")
		return
	}
	chatsResp := make([]*ChatResp, 0, len(chats))
	for _, chat := range chats {
		chatsResp = append(chatsResp, &ChatResp{
			Username:    chat.Username,
			Avatar:      chat.Avatar,
			Me:          chat.IDSender == strconv.FormatUint(uint64(id), 10),
			Time:        chat.Time,
			LastMessage: chat.Text,
			ID:          chat.ID,
		})
	}
	sort.Slice(chatsResp, func(i, j int) bool {
		return chatsResp[i].Time.Before(chatsResp[j].Time)
	})
	chatsListResp := &ChatsListResp{
		Chats: chatsResp,
	}
	utility.SendData(r.Context(), w, chatsListResp)
}

func (ch *ChatHanlder) GetListMessages(w http.ResponseWriter, r *http.Request) {
	loggerHandler := slog.With(slog.String("url", r.URL.Path))
	loggerHandler.InfoContext(r.Context(), "Start GetListMessages")

	id, _ := auth.GetIdFromContext(r)
	nameChat := r.PathValue("idChat")
	if strings.HasPrefix(nameChat, "id") {
		nameChat = nameChat[2:]
	} else {
		loggerHandler.ErrorContext(r.Context(), "Error get list messages not id")
		utility.SendError(w, http.StatusUnprocessableEntity, "")
		return
	}
	idChat, err := strconv.Atoi(nameChat)
	if err != nil {
		loggerHandler.ErrorContext(r.Context(), "Error get list messages atoi: "+err.Error())
		utility.SendError(w, http.StatusUnprocessableEntity, "")
		return
	}
	idRecipient := uint32(idChat)
	messages, user, err := ch.uc.ListMessages(r.Context(), id, idRecipient)
	if err != nil {
		loggerHandler.ErrorContext(logger.ErrorCtx(r.Context(), err), "Error get list messages: "+err.Error())
		utility.SendError(w, http.StatusUnprocessableEntity, "")
		return
	}
	messageResp := make([]*MessageResp, 0, len(messages))
	for _, message := range messages {
		messageResp = append(messageResp, &MessageResp{
			Text: message.Text,
			Me:   message.IDSender == id,
			Time: message.Time,
		})
	}
	messageListResp := &MessageListResp{
		ID:       user.Id,
		Messages: messageResp,
		Username: user.Username,
		Avatar:   user.Image,
	}
	utility.SendData(r.Context(), w, messageListResp)
}

func (ch *ChatHanlder) SendMessageHandler(w http.ResponseWriter, r *http.Request) {
	loggerHandler := slog.With(slog.String("url", r.URL.Path))
	loggerHandler.InfoContext(r.Context(), "Start SendMessageHandler")

	id, _ := auth.GetIdFromContext(r)
	var req MessagePostRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		loggerHandler.ErrorContext(r.Context(), "Error send message handler: "+err.Error())
		utility.SendError(w, http.StatusUnprocessableEntity, "")
		return
	}
	nameChat := r.PathValue("idChat")
	if strings.HasPrefix(nameChat, "id") {
		nameChat = nameChat[2:]
	} else {
		loggerHandler.ErrorContext(r.Context(), "Error send message hanlder not id")
		utility.SendError(w, http.StatusUnprocessableEntity, "")
		return
	}
	idChat, err := strconv.Atoi(nameChat)
	if err != nil {
		loggerHandler.ErrorContext(r.Context(), "Error send message hanlder atoi:"+err.Error())
		utility.SendError(w, http.StatusUnprocessableEntity, "")
		return
	}
	idRecipient := uint32(idChat)
	err = ch.uc.SendMessage(r.Context(), id, idRecipient, req.Mesage.Text)
	if err != nil {
		loggerHandler.ErrorContext(logger.ErrorCtx(r.Context(), err), "Error get list messages: "+err.Error())
		utility.SendError(w, http.StatusUnprocessableEntity, "")
		return
	}
}
