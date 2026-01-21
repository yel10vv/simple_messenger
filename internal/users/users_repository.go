package users

import (
	"context"
	"database/sql"
	"fmt"

	"log/slog"
	"strconv"
	"time"

	"gitlab.com/Linkimania/Me/internal/logger"
)

type CashDB interface {
	SetUserById(ctx context.Context, id uint32, user *User)
	GetUserById(ctx context.Context, id uint32) *User
	DelUserByUd(ctx context.Context, id uint32)
}

type UserRepository struct {
	db   *sql.DB
	cash CashDB
}

func NewUserRepository(db *sql.DB, cash CashDB) *UserRepository {
	return &UserRepository{db: db, cash: cash}
}

type DB interface {
	QueryRow(query string, args ...any) *sql.Row
}

func (ur *UserRepository) ClearDB() error {
	_, err := ur.db.Exec("TRUNCATE TABLE users RESTART IDENTITY CASCADE;")
	return err
}

func (ur *UserRepository) CheckExistUsername(ctx context.Context, tx DB, username string) error {
	slog.InfoContext(ctx, "Start CheckExistUsername")

	name := ""
	err := tx.QueryRow(`SELECT username FROM users WHERE username = $1;`, username).Scan(&name)
	switch {
	case err == sql.ErrNoRows:
		return nil
	case err != nil:
		return err
	default:
		return ErrExistUser
	}
}

func (ur *UserRepository) CheckExistEmail(ctx context.Context, tx DB, email string) error {
	slog.InfoContext(ctx, "Start CheckExistEmail")

	name := ""
	err := tx.QueryRow(`SELECT email FROM users WHERE email = $1;`, email).Scan(&name)
	switch {
	case err == sql.ErrNoRows:
		return nil
	case err != nil:
		return err
	default:
		return ErrExistEmail
	}
}

func (ur *UserRepository) AddNewUser(ctx context.Context, tx DB, username, email string, password []byte, avatar string) (uint32, error) {
	slog.InfoContext(ctx, "Start AddNewUser")

	id := uint32(0)
	err := tx.QueryRow(`INSERT INTO users (username, email, avatar, password) VALUES ($1, $2, $3, $4) RETURNING id;`, username, email, avatar, password).Scan(&id)
	return id, err
}

func (ur *UserRepository) NewUser(ctx context.Context, username, email string, password []byte) (*User, error) {
	slog.InfoContext(ctx, "Start NewUser")

	tx, err := ur.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return nil, logger.WrapError(ctx, fmt.Errorf("new user tx: %w", err))
	}
	defer func() {
		_ = tx.Rollback()
	}()
	err = ur.CheckExistUsername(ctx, tx, username)
	if err != nil {
		return nil, logger.WrapError(ctx, fmt.Errorf("new user check username: %w", err))
	}
	err = ur.CheckExistEmail(ctx, tx, email)
	if err != nil {
		return nil, logger.WrapError(ctx, fmt.Errorf("new user check email: %w", err))
	}
	id, err := ur.AddNewUser(ctx, tx, username, email, password, "avatar.jpg")
	if err != nil {
		return nil, logger.WrapError(ctx, fmt.Errorf("new user add: %w", err))
	}
	err = tx.Commit()
	if err != nil {
		return nil, logger.WrapError(ctx, fmt.Errorf("new user commit: %w", err))
	}
	user := &User{
		Username: username,
		Email:    email,
		Image:    "avatar.jpg",
		Id:       strconv.FormatUint(uint64(id), 10),
	}

	slog.InfoContext(ctx, "End NewUser")
	return user, nil
}

func (ur *UserRepository) GetUser(ctx context.Context, id uint32) (*User, error) {
	slog.InfoContext(ctx, "Start GetUser")

	user := ur.cash.GetUserById(context.Background(), id)
	if user != nil {
		return user, nil
	}
	user = &User{}
	err := ur.db.QueryRow(`SELECT id, email, username, avatar FROM users WHERE id = $1;`, id).Scan(&user.Id, &user.Email, &user.Username, &user.Image)
	switch {
	case err == sql.ErrNoRows:
		return nil, logger.WrapError(ctx, ErrNotExistUser)
	case err != nil:
		return nil, logger.WrapError(ctx, fmt.Errorf("get user id: %w", err))
	}

	ur.cash.SetUserById(context.Background(), id, user)

	slog.InfoContext(ctx, "End GetUser")
	return user, nil
}

func (ur *UserRepository) GetUserByUsername(ctx context.Context, username string) (*User, error) {
	slog.InfoContext(ctx, "Start GetUserByUsername")

	user := &User{}
	err := ur.db.QueryRow(`SELECT id, email, username, avatar FROM users WHERE username = $1;`, username).Scan(&user.Id, &user.Email, &user.Username, &user.Image)
	switch {
	case err == sql.ErrNoRows:
		return nil, logger.WrapError(ctx, ErrNotExistUser)
	case err != nil:
		return nil, logger.WrapError(ctx, fmt.Errorf("get user username: %w", err))
	}

	slog.InfoContext(ctx, "End GetUserByUsername")
	return user, nil
}

func (ur *UserRepository) LoginUser(ctx context.Context, username string) (*LoginUser, error) {
	slog.InfoContext(ctx, "Start LoginUser")

	var id uint32
	password := []byte{}
	err := ur.db.QueryRow(`SELECT id, password FROM users WHERE username = $1;`, username).Scan(&id, &password)
	switch {
	case err == sql.ErrNoRows:
		return nil, logger.WrapError(ctx, ErrNotExistUser)
	case err != nil:
		return nil, logger.WrapError(ctx, fmt.Errorf("login user: %w", err))
	}

	slog.InfoContext(ctx, "End LoginUser")
	return &LoginUser{
		ID:       strconv.FormatUint(uint64(id), 10),
		Password: password,
	}, nil
}

func (ur *UserRepository) DeleteUser(ctx context.Context, id uint32) error {
	slog.InfoContext(ctx, "Start DeleteUser")

	ur.cash.DelUserByUd(context.Background(), id)

	_, err := ur.db.Exec(`DELETE FROM users WHERE id = $1;`, id)
	if err != nil {
		return logger.WrapError(ctx, fmt.Errorf("delete user: %w", err))
	}
	time.Sleep(time.Millisecond * 100)

	ur.cash.DelUserByUd(context.Background(), id)

	slog.InfoContext(ctx, "End DeleteUser")
	return nil
}

func (ur *UserRepository) ChangeUsername(ctx context.Context, id uint32, newUsername string) (*User, error) {
	slog.InfoContext(ctx, "Start ChangeUsername")

	ur.cash.DelUserByUd(context.Background(), id)

	tx, err := ur.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return nil, logger.WrapError(ctx, fmt.Errorf("change username tx: %w", err))
	}
	defer func() {
		_ = tx.Rollback()
	}()

	err = ur.CheckExistUsername(ctx, tx, newUsername)
	if err != nil {
		return nil, logger.WrapError(ctx, fmt.Errorf("change username: %w", err))
	}

	user := &User{}
	err = tx.QueryRow(`UPDATE users SET username = $1 WHERE id = $2 RETURNING email, username, avatar;`, newUsername, id).Scan(&user.Email, &user.Username, &user.Image)
	if err != nil {
		return nil, logger.WrapError(ctx, fmt.Errorf("change username tx: %w", err))
	}

	err = tx.Commit()
	if err != nil {
		return nil, logger.WrapError(ctx, fmt.Errorf("change username commit: %w", err))
	}

	time.Sleep(time.Millisecond * 100)
	ur.cash.DelUserByUd(context.Background(), id)

	slog.InfoContext(ctx, "End ChangeUsername")
	return user, nil
}

func (ur *UserRepository) ChangeEmail(ctx context.Context, id uint32, newEmail string) (*User, error) {
	slog.InfoContext(ctx, "Start ChangeEmail")

	ur.cash.DelUserByUd(context.Background(), id)

	tx, err := ur.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return nil, logger.WrapError(ctx, fmt.Errorf("change email tx: %w", err))
	}
	defer func() {
		_ = tx.Rollback()
	}()

	err = ur.CheckExistEmail(ctx, tx, newEmail)
	if err != nil {
		return nil, logger.WrapError(ctx, fmt.Errorf("change email: %w", err))
	}

	user := &User{}
	err = tx.QueryRow(`UPDATE users SET email = $1 WHERE id = $2 RETURNING email, username, avatar;`, newEmail, id).Scan(&user.Email, &user.Username, &user.Image)
	if err != nil {
		return nil, logger.WrapError(ctx, fmt.Errorf("change email: %w", err))
	}

	err = tx.Commit()
	if err != nil {
		return nil, logger.WrapError(ctx, fmt.Errorf("change username commit: %w", err))
	}

	time.Sleep(time.Millisecond * 100)
	ur.cash.DelUserByUd(context.Background(), id)

	slog.InfoContext(ctx, "End ChangeEmail")
	return user, nil
}

func (ur *UserRepository) ChangePassword(ctx context.Context, id uint32, newPassword []byte) error {
	slog.InfoContext(ctx, "Start ChangePassword")

	_, err := ur.db.Exec(`UPDATE users SET password = $1 WHERE id = $2;`, newPassword, id)
	if err != nil {
		return logger.WrapError(ctx, fmt.Errorf("change password: %w", err))
	}
	return nil
}

func (ur *UserRepository) ChangeImage(ctx context.Context, id uint32, newImage string) error {
	slog.InfoContext(ctx, "Start ChangeImage")

	ur.cash.DelUserByUd(context.Background(), id)

	_, err := ur.db.Exec(`UPDATE users SET avatar = $1 WHERE id = $2;`, newImage, id)
	if err != nil {
		return logger.WrapError(ctx, fmt.Errorf("change image: %w", err))
	}

	time.Sleep(time.Millisecond * 100)
	ur.cash.DelUserByUd(context.Background(), id)

	slog.InfoContext(ctx, "End ChangeImage")
	return nil
}
