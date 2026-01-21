package users

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"strconv"

	"github.com/gofrs/uuid"

	"gitlab.com/Linkimania/Me/internal/logger"
	"gitlab.com/Linkimania/Me/internal/utility"
)

type UserDB interface {
	NewUser(ctx context.Context, username, email string, password []byte) (*User, error)
	GetUser(ctx context.Context, id uint32) (*User, error)
	GetUserByUsername(ctx context.Context, username string) (*User, error)
	LoginUser(ctx context.Context, username string) (*LoginUser, error)
	DeleteUser(ctx context.Context, id uint32) error
	ChangeUsername(ctx context.Context, id uint32, newUsername string) (*User, error)
	ChangeEmail(ctx context.Context, id uint32, newEmail string) (*User, error)
	ChangePassword(ctx context.Context, d uint32, newPassword []byte) error
	ChangeImage(ctx context.Context, id uint32, newImage string) error
}

type UserFS interface {
	GetObject(ctx context.Context, fileName string) ([]byte, error)
	PutObject(ctx context.Context, objectKey string, body io.Reader, id string) error
}

type UserToken interface {
	Create(ctx context.Context, id string) (string, error)
	Check(ctx context.Context, value string) (string, error)
}

type UserUseCase struct {
	db      UserDB
	fs      UserFS
	tokenSt UserToken
}

func NewUserUseCase(db UserDB, fs UserFS, tokenSt UserToken) *UserUseCase {
	return &UserUseCase{
		db:      db,
		fs:      fs,
		tokenSt: tokenSt,
	}
}

func (uc *UserUseCase) CreateUser(ctx context.Context, userInput *NewUserInput) (string, error) {
	ctx = logger.WithLogEmail(ctx, userInput.Username)
	ctx = logger.WithLogUsername(ctx, userInput.Username)
	ctx = logger.WithLogPassword(ctx, userInput.Password)
	slog.InfoContext(ctx, "Start CreateUser")

	salt, err := utility.GenerateSalt()
	if err != nil {
		return "", logger.WrapError(ctx, fmt.Errorf("create user generate salt: %w", err))
	}
	password := utility.HashPassword([]byte(userInput.Password), salt)
	ctx = logger.WithLogPasswordHash(ctx, string(password))

	user, err := uc.db.NewUser(ctx, userInput.Username, userInput.Email, password)
	if err != nil {
		return "", fmt.Errorf("create user: %w", err)
	}

	seeVal, err := uc.tokenSt.Create(ctx, user.Id)
	if err != nil {
		return "", fmt.Errorf("create user: %w", err)
	}

	slog.InfoContext(ctx, "End CreateUser")
	return seeVal, nil
}

func (uc *UserUseCase) Login(ctx context.Context, userInput *SignUserInput) (string, error) {
	ctx = logger.WithLogUsername(ctx, userInput.Username)
	ctx = logger.WithLogPassword(ctx, userInput.Password)
	slog.InfoContext(ctx, "Start Login")

	user, err := uc.db.LoginUser(ctx, userInput.Username)
	if err != nil {
		return "", fmt.Errorf("login user: %w", err)
	}

	salt := slices.Clone(user.Password)[:8]
	haspPass := utility.HashPassword([]byte(userInput.Password), salt)
	if !bytes.Equal(user.Password, haspPass) {
		return "", logger.WrapError(ctx, ErrPassInvalid)
	}

	sessVal, err := uc.tokenSt.Create(ctx, user.ID)
	if err != nil {
		return "", fmt.Errorf("login user: %w", err)
	}

	slog.InfoContext(ctx, "End Login")
	return sessVal, nil
}

func (uc *UserUseCase) Profile(ctx context.Context, id uint32) (*User, error) {
	slog.InfoContext(ctx, "Profile")

	user, err := uc.db.GetUser(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("profile: %w", err)
	}
	return user, nil
}

func (uc *UserUseCase) ChangeUsername(ctx context.Context, id uint32, username string) (*User, error) {
	ctx = logger.WithLogUsername(ctx, username)
	slog.InfoContext(ctx, "ChangeUsername")

	user, err := uc.db.ChangeUsername(ctx, id, username)
	if err != nil {
		return nil, fmt.Errorf("change username: %w", err)
	}

	return user, nil
}

func (uc *UserUseCase) ChangeEmail(ctx context.Context, id uint32, email string) (*User, error) {
	ctx = logger.WithLogEmail(ctx, email)
	slog.InfoContext(ctx, "ChangeEmail")

	user, err := uc.db.ChangeEmail(ctx, id, email)
	if err != nil {
		return nil, fmt.Errorf("change email: %w", err)
	}
	return user, nil
}

func (uc *UserUseCase) ChangePassword(ctx context.Context, id uint32, password string) error {
	ctx = logger.WithLogPassword(ctx, password)
	slog.InfoContext(ctx, "Start ChangePassword")

	salt, err := utility.GenerateSalt()
	if err != nil {
		return logger.WrapError(ctx, fmt.Errorf("change password generate salt %w", err))
	}
	newPassword := utility.HashPassword([]byte(password), salt)
	ctx = logger.WithLogPasswordHash(ctx, string(newPassword))

	err = uc.db.ChangePassword(ctx, id, newPassword)
	if err != nil {
		return fmt.Errorf("change password: %w", err)
	}
	return nil
}

func (uc *UserUseCase) Delete(ctx context.Context, id uint32) error {
	slog.InfoContext(ctx, "Delete")

	err := uc.db.DeleteUser(ctx, id)
	if err != nil {
		return fmt.Errorf("delete: %w", err)
	}
	return nil
}

// another dir
func (uc *UserUseCase) GetImage(ctx context.Context, imageName string) ([]byte, error) {
	slog.InfoContext(ctx, "GetImage")

	data, err := uc.fs.GetObject(context.TODO(), imageName)
	if err != nil {
		return nil, fmt.Errorf("get image: %w", err)
	}
	return data, nil
}

func (uc *UserUseCase) ChangeAvatar(ctx context.Context, id uint32, data io.Reader) (string, error) {
	slog.InfoContext(ctx, "Start ChangeAvatar")

	photoUUID, _ := uuid.NewV4()
	newImage := photoUUID.String() + ".jpg"
	err := uc.fs.PutObject(ctx, newImage, data, strconv.FormatUint(uint64(id), 10))
	if err != nil {
		return "", fmt.Errorf("change avatar: %w", err)
	}

	ctx = logger.WithLogAvatar(ctx, newImage)
	err = uc.db.ChangeImage(ctx, id, newImage)
	if err != nil {
		return "", fmt.Errorf("change avatar: %w", err)
	}

	slog.InfoContext(ctx, "End ChangeAvatar")
	return newImage, nil
}

func (uc *UserUseCase) Search(ctx context.Context, username string) (*User, error) {
	slog.InfoContext(ctx, "Start Search")

	user, err := uc.db.GetUserByUsername(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}
	return user, err
}
