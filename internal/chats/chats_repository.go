package chats

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"

	"gitlab.com/Linkimania/Me/internal/logger"
)

type ChatI interface {
	CheckChat(ctx context.Context, tx DBChats, idSender, idRecipient uint32) (uint32, bool, error)
	AddNewChat(ctx context.Context, tx DBChats) (uint32, error)
	AddMembersToChat(ctx context.Context, tx DBChats, idChat, idSender, idRecipient uint32) error
	GetListChatsDB(ctx context.Context, tx DBChats, idUser uint32) ([]*Chat, error)
}

type ChatDB struct {
}

func NewChatDB() *ChatDB {
	return &ChatDB{}
}

type ChatRepository struct {
	db   *sql.DB
	crud ChatI
}

func NewChatRepository(db *sql.DB, crud ChatI) *ChatRepository {
	return &ChatRepository{
		db:   db,
		crud: crud,
	}
}

type DBChats interface {
	QueryRow(query string, args ...any) *sql.Row
	Query(query string, args ...any) (*sql.Rows, error)
	Exec(query string, args ...any) (sql.Result, error)
}

func (cr *ChatRepository) ClearDB() error {
	_, err := cr.db.Exec("TRUNCATE TABLE chats RESTART IDENTITY CASCADE;")
	return err
}

func (ch *ChatDB) CheckChat(ctx context.Context, tx DBChats, idSender, idRecipient uint32) (uint32, bool, error) {
	var id uint32
	err := tx.QueryRow(`SELECT cm1.chat_id FROM chat_members cm1
				JOIN chat_members cm2 ON cm1.chat_id = cm2.chat_id
				WHERE cm1.user_id = $1 AND cm2.user_id = $2;`, idSender, idRecipient).Scan(&id)
	switch {
	case err == sql.ErrNoRows:
		return 0, false, nil
	case err != nil:
		return 0, false, fmt.Errorf("check chat %v", err)
	}
	return id, true, nil
}

func (cr *ChatRepository) CheckExistChat(ctx context.Context, idSender, idRecipient uint32) (uint32, bool, error) {
	slog.InfoContext(ctx, "CheckExistChat")
	idChat, exist, err := cr.crud.CheckChat(ctx, cr.db, idSender, idRecipient)
	if err != nil {
		return 0, false, logger.WrapError(ctx, err)
	}
	return idChat, exist, nil
}

func (ch *ChatDB) AddNewChat(ctx context.Context, tx DBChats) (uint32, error) {
	var id uint32
	err := tx.QueryRow(`INSERT INTO chats DEFAULT VALUES RETURNING id;`).Scan(&id)
	return id, err
}

func (ch *ChatDB) AddMembersToChat(ctx context.Context, tx DBChats, idChat, idSender, idRecipient uint32) error {
	_, err := tx.Exec(`INSERT INTO chat_members (chat_id, user_id) VALUES ($1, $2), ($1, $3);`, idChat, idSender, idRecipient)
	return err
}

func (cr *ChatRepository) CreateChat(ctx context.Context, idSender, idRecipient uint32) (uint32, error) {
	slog.InfoContext(ctx, "CreateChat")

	tx, err := cr.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return 0, logger.WrapError(ctx, fmt.Errorf("create chat TX %v", err))
	}
	defer func() {
		_ = tx.Rollback()
	}()

	idChat, err := cr.crud.AddNewChat(ctx, cr.db)
	if err != nil {
		return idChat, logger.WrapError(ctx, fmt.Errorf("create chat %v", err))
	}
	err = cr.crud.AddMembersToChat(ctx, cr.db, idChat, idSender, idRecipient)
	if err != nil {
		return idChat, logger.WrapError(ctx, fmt.Errorf("add members chat %v", err))
	}

	err = tx.Commit()
	if err != nil {
		return 0, logger.WrapError(ctx, fmt.Errorf("create chat commit %v", err))
	}
	return idChat, nil
}

func (ch *ChatDB) GetListChatsDB(ctx context.Context, tx DBChats, idUser uint32) ([]*Chat, error) {
	rows, err := tx.Query(`SELECT u.id, u.username, u.avatar, mm.text, mm.sent_at, mm.sender_id FROM chat_members cm
				JOIN chats c ON cm.chat_id = c.id
				JOIN chat_members  cm2 ON c.id = cm2.chat_id
				JOIN users u ON u.id = cm2.user_id
				JOIN (SELECT DISTINCT ON (chat_id) * FROM messages
						ORDER BY chat_id, sent_at DESC) mm ON c.id = mm.chat_id
				WHERE cm.user_id = $1 AND cm2.user_id != $1
				ORDER BY mm.sent_at DESC;`, idUser)
	if err != nil {
		return nil, fmt.Errorf("get list chats %v", err)
	}
	defer func() {
		_ = rows.Close()
	}()
	chats := make([]*Chat, 0)
	for rows.Next() {
		chat := &Chat{}
		err = rows.Scan(&chat.ID, &chat.Username, &chat.Avatar, &chat.Text, &chat.Time, &chat.IDSender)
		if err != nil {
			return nil, fmt.Errorf("scan list chat %v", err)
		}
		chats = append(chats, chat)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("get list chats2 %v", err)
	}
	return chats, nil
}

func (cr *ChatRepository) GetListChats(ctx context.Context, idUser uint32) ([]*Chat, error) {
	slog.InfoContext(ctx, "GetListChats")
	chats, err := cr.crud.GetListChatsDB(ctx, cr.db, idUser)
	if err != nil {
		return nil, logger.WrapError(ctx, err)
	}
	return chats, nil
}
