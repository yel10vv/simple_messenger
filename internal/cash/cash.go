package cash

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
	"gitlab.com/Linkimania/Me/internal/users"
)

// errors
var (
	ErrUserEmpty error = errors.New("not user")
)

type cashDB struct {
	conn *redis.Client
}

func NewCashDB(conn *redis.Client) *cashDB {
	return &cashDB{
		conn: conn,
	}
}

func IDToKey(id uint32) string {
	idDB := strconv.FormatUint(uint64(id), 10)
	key := fmt.Sprintf("user:%v", idDB)
	return key
}

func (db *cashDB) SetUserById(ctx context.Context, id uint32, user *users.User) {
	slog.InfoContext(ctx, "Cash SetUserById")
	key := IDToKey(id)
	_, err := db.conn.TxPipelined(ctx, func(p redis.Pipeliner) error {
		p.HSet(ctx, key, user)
		p.Expire(ctx, key, time.Hour)
		return nil
	})
	if err != nil {
		slog.ErrorContext(ctx, "Cash SetUserById: "+err.Error())
	}
}

func (db *cashDB) GetUserById(ctx context.Context, id uint32) *users.User {
	slog.InfoContext(ctx, "Cash GetUserById")
	key := IDToKey(id)
	var user users.User
	res := db.conn.HGetAll(ctx, key)
	if res.Err() != nil {
		slog.ErrorContext(ctx, "Cash GetUserById: "+res.Err().Error())
		return nil
	}
	if len(res.Val()) == 0 {
		return nil
	}
	if err := res.Scan(&user); err != nil {
		slog.ErrorContext(ctx, "Cash GetUserById: "+err.Error())
		return nil
	}
	return &user
}

func (db *cashDB) DelUserByUd(ctx context.Context, id uint32) {
	slog.InfoContext(ctx, "Cash DelUserByUd")
	key := IDToKey(id)
	var err error
	for t := 0; t < 3; t++ {
		_, err = db.conn.Del(ctx, key).Result()
		if err == nil {
			return
		}
		slog.DebugContext(ctx, fmt.Sprintf("Error redis del times = %v err = %v", t+1, err))
		time.Sleep(100 * time.Millisecond)
	}
	if err != nil {
		slog.ErrorContext(ctx, "Cash DelUserByUd: "+err.Error())
	}
}
