package chats

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"gitlab.com/Linkimania/Me/internal/logger"
)

type MessageI interface {
	AddNewMessage(ctx context.Context, tx DBMessage, idChat, idSender uint32, text string, timeMessage time.Time) error
	GetListMessagesFromDB(ctx context.Context, tx DBMessage, idUser, idRecipient uint32) ([]*Message, error)
}

type MessageDB struct {
}

func NewMessageDB() *MessageDB {
	return &MessageDB{}
}

type MessageRepository struct {
	db   *sql.DB
	crud MessageI
}

func NewMessageRepository(db *sql.DB, crud MessageI) *MessageRepository {
	return &MessageRepository{
		db:   db,
		crud: crud,
	}
}

type DBMessage interface {
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
	Exec(query string, args ...any) (sql.Result, error)
}

func (md *MessageDB) AddNewMessage(ctx context.Context, tx DBMessage, idChat, idSender uint32, text string, timeMessage time.Time) error {
	_, err := tx.Exec(`INSERT INTO messages (chat_id, sender_id, text, sent_at) 
						VALUES ($1, $2, $3, $4);`, idChat, idSender, text, timeMessage)
	return err
}

func (mr *MessageRepository) CreateMessage(ctx context.Context, idChat, idSender uint32, text string) (*Message, error) {
	ctx = logger.WithLogChatID(ctx, idChat)
	ctx = logger.WithLogSenderID(ctx, idSender)
	slog.InfoContext(ctx, "create mesage")

	timeMessage := time.Now().UTC()
	err := mr.crud.AddNewMessage(ctx, mr.db, idChat, idSender, text, timeMessage)
	if err != nil {
		return nil, logger.WrapError(ctx, fmt.Errorf("add message db %v", err))
	}
	message := &Message{
		Text:     text,
		Time:     timeMessage,
		IDSender: idSender,
	}
	return message, nil
}

func (md *MessageDB) GetListMessagesFromDB(ctx context.Context, tx DBMessage, idUser, idRecipient uint32) ([]*Message, error) {
	rows, err := tx.Query(`SELECT m.text, m.sender_id, m.sent_at FROM chat_members cm1
							JOIN chat_members cm2 ON cm1.chat_id = cm2.chat_id
							JOIN messages m ON cm1.chat_id = m.chat_id
							WHERE cm1.user_id = $1 AND cm2.user_id = $2;`, idUser, idRecipient)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return make([]*Message, 0), nil
		}
		return nil, fmt.Errorf("get list messages %v", err)
	}
	defer func() {
		_ = rows.Close()
	}()
	messages := make([]*Message, 0)
	for rows.Next() {
		message := &Message{}
		err = rows.Scan(&message.Text, &message.IDSender, &message.Time)
		if err != nil {
			return nil, fmt.Errorf("scan list messages %v", err)
		}
		messages = append(messages, message)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("get list messages2 %v", err)
	}
	return messages, nil
}

func (mr *MessageRepository) GetListMessages(ctx context.Context, idUser, idChat uint32) ([]*Message, error) {
	slog.InfoContext(ctx, "GetListMessages")
	messages, err := mr.crud.GetListMessagesFromDB(ctx, mr.db, idUser, idChat)
	if err != nil {
		return nil, logger.WrapError(ctx, err)
	}
	return messages, nil
}
