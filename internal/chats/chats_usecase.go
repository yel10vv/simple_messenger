package chats

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"

	"gitlab.com/Linkimania/Me/internal/logger"
	"gitlab.com/Linkimania/Me/internal/users"
)

type Creater interface {
	CreateChat(ctx context.Context, id, idRecipient uint32, user *users.User) (uint32, error)
	CreateMessage(ctx context.Context, idChat, id, idRecipient uint32, text string) error
}

type ChatRepo interface {
	CreateChat(ctx context.Context, idSender, idRecipient uint32) (uint32, error)
	GetListChats(ctx context.Context, idUser uint32) ([]*Chat, error)
	CheckExistChat(ctx context.Context, idSender, idRecipient uint32) (uint32, bool, error)
}

type MessageRepo interface {
	GetListMessages(ctx context.Context, idUser, idChat uint32) ([]*Message, error)
	CreateMessage(ctx context.Context, idChat, idSender uint32, text string) (*Message, error)
}

type UserRepo interface {
	GetUser(ctx context.Context, idRecipient uint32) (*users.User, error)
}

type ChatWSI interface {
	SendMessageToWS(ctx context.Context, idUser uint32, message *ResponceWS)
}

type createrObject struct {
	dbUser    UserRepo
	dbChat    ChatRepo
	dbMessage MessageRepo
	ws        ChatWSI
}

func NewCreaterObject(dbUser UserRepo, dbChat ChatRepo, dbMessage MessageRepo, ws ChatWSI) *createrObject {
	return &createrObject{
		dbUser:    dbUser,
		dbChat:    dbChat,
		dbMessage: dbMessage,
		ws:        ws,
	}
}

type ChatUseCase struct {
	dbChat  ChatRepo
	dbMess  MessageRepo
	dbUser  UserRepo
	creater Creater
	wsHub   ChatWSI
}

func NewChatUseCase(dbChat ChatRepo, dbMess MessageRepo, dbUser UserRepo, wsHub ChatWSI, creater Creater) *ChatUseCase {
	return &ChatUseCase{
		dbChat:  dbChat,
		dbMess:  dbMess,
		dbUser:  dbUser,
		creater: creater,
		wsHub:   wsHub,
	}
}

func (uc *ChatUseCase) Profile(ctx context.Context, id uint32) (*users.User, error) {
	slog.InfoContext(ctx, "Profile")

	user, err := uc.dbUser.GetUser(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("profile: %w", err)
	}
	return user, err
}

func (uc *ChatUseCase) ListChats(ctx context.Context, id uint32) ([]*Chat, error) {
	slog.InfoContext(ctx, "ListChats")

	chats, err := uc.dbChat.GetListChats(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("list chast: %w", err)
	}
	return chats, err
}

func (uc *ChatUseCase) ListMessages(ctx context.Context, id, idRecipient uint32) ([]*Message, *users.User, error) {
	ctx = logger.WithLogRecipientID(ctx, idRecipient)
	slog.InfoContext(ctx, "Start ListMessages")

	user, err := uc.dbUser.GetUser(ctx, idRecipient)
	if err != nil {
		return nil, nil, fmt.Errorf("list messager user: %w", err)
	}

	messages, err := uc.dbMess.GetListMessages(ctx, id, idRecipient)
	if err != nil {
		return nil, nil, fmt.Errorf("list messages: %w", err)
	}
	slog.InfoContext(ctx, "End ListMessages")
	return messages, user, nil
}

func (ch *createrObject) CreateChat(ctx context.Context, id, idRecipient uint32, user *users.User) (uint32, error) {
	ctx = logger.WithLogRecipientID(ctx, idRecipient)
	slog.InfoContext(ctx, "Start CreateChat")

	idChat, err := ch.dbChat.CreateChat(ctx, id, idRecipient)
	if err != nil {
		return 0, fmt.Errorf("create chat db: %w", err)
	}

	ch.ws.SendMessageToWS(ctx, idRecipient,
		&ResponceWS{
			Chat: &ChatWS{
				IDChat:   strconv.FormatUint(uint64(id), 10),
				Username: user.Username,
				Avatar:   user.Image,
			},
			Type: ChatToRecipient,
		})

	userRecipient, err := ch.dbUser.GetUser(ctx, idRecipient)
	if err != nil {
		slog.ErrorContext(ctx, "get user")
	} else {
		ch.ws.SendMessageToWS(ctx, id,
			&ResponceWS{
				Chat: &ChatWS{
					IDChat:   strconv.FormatUint(uint64(idRecipient), 10),
					Username: userRecipient.Username,
					Avatar:   userRecipient.Image,
				},
				Type: ChatToSender,
			})
	}

	slog.InfoContext(ctx, "End CreateChat")
	return idChat, nil
}

func (ch *createrObject) CreateMessage(ctx context.Context, idChat, id, idRecipient uint32, text string) error {
	ctx = logger.WithLogRecipientID(ctx, idRecipient)
	ctx = logger.WithLogChatID(ctx, idChat)
	slog.InfoContext(ctx, "Start CreateMessage")

	message, err := ch.dbMessage.CreateMessage(ctx, idChat, id, text)
	if err != nil {
		return fmt.Errorf("create message: %w", err)
	}

	ch.ws.SendMessageToWS(ctx, idRecipient,
		&ResponceWS{
			Message: &MessageWS{
				Text:     text,
				IDSender: strconv.FormatUint(uint64(id), 10),
				Me:       false,
				Time:     message.Time,
			},
			Type: MessageToRecipient,
		},
	)

	ch.ws.SendMessageToWS(ctx, id,
		&ResponceWS{
			Message: &MessageWS{
				Text:        text,
				IDRecipient: strconv.FormatUint(uint64(idRecipient), 10),
				Me:          true,
				Time:        message.Time,
			},
			Type: MessageToSender,
		},
	)
	slog.InfoContext(ctx, "End CreateMessage")
	return nil
}

func (uc *ChatUseCase) SendMessage(ctx context.Context, id, idRecipient uint32, text string) error {
	ctx = logger.WithLogRecipientID(ctx, idRecipient)
	ctx = logger.WithLogText(ctx, text)
	slog.InfoContext(ctx, "Start SendMessage")

	user, err := uc.dbUser.GetUser(ctx, id)
	if err != nil {
		return fmt.Errorf("get user: %w", err)
	}
	_, err = uc.dbUser.GetUser(ctx, idRecipient)
	if err != nil {
		return fmt.Errorf("get recipient: %w", err)
	}
	idChatExist, exist, err := uc.dbChat.CheckExistChat(ctx, id, idRecipient)
	if err != nil {
		return fmt.Errorf("check chat: %w", err)
	}
	if !exist {
		idChatExist, err = uc.creater.CreateChat(ctx, id, idRecipient, user)
		if err != nil {
			return fmt.Errorf("create chat: %w", err)
		}
	}

	ctx = logger.WithLogChatID(ctx, idChatExist)
	err = uc.creater.CreateMessage(ctx, idChatExist, id, idRecipient, text)
	if err != nil {
		return fmt.Errorf("create mesage: %w", err)
	}

	slog.InfoContext(ctx, "End SendMessage")
	return nil
}
