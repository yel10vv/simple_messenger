package token

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"gitlab.com/Linkimania/Me/internal/logger"
)

//"github.com/golang-jwt/jwt/v5"

type Times interface {
	Get() int64
}

type JwtToken struct {
	key []byte
	t   Times
}

func NewJwtToken(key []byte, t Times) *JwtToken {
	return &JwtToken{key: key, t: t}
}

func (j *JwtToken) Create(ctx context.Context, id string) (string, error) {
	slog.InfoContext(ctx, "Start create token")

	token := jwt.NewWithClaims(jwt.SigningMethodHS256,
		jwt.MapClaims{
			"sub": id,
			"exp": time.Now().Add(time.Hour).Unix(),
		},
	)
	sessVal, err := token.SignedString(j.key)
	if err != nil {
		return "", logger.WrapError(ctx, fmt.Errorf("create token %v", err))
	}

	slog.InfoContext(ctx, "Create token")
	return sessVal, nil
}

func (j *JwtToken) Check(ctx context.Context, value string) (string, error) {
	slog.InfoContext(ctx, "Start check token")

	token, err := jwt.Parse(value, func(token *jwt.Token) (any, error) {
		payload, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return "", errors.New("token to jwt.MapClaims")
		}
		tmpTime, ok := payload["exp"].(float64)
		if !ok {
			return "", errors.New("token no exp field")
		}
		expTime := int64(tmpTime)
		if expTime < time.Now().Unix() {
			return nil, errors.New("time Except")
		}
		return j.key, nil
	}, jwt.WithValidMethods(([]string{"HS256"})))

	if err != nil {
		return "", logger.WrapError(ctx, fmt.Errorf("token invalid %v", err))
	}
	payload, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", logger.WrapError(ctx, errors.New("token to jwt.MapClaims2"))
	}
	id, ok := payload["sub"].(string)
	if !ok {
		return "", logger.WrapError(ctx, errors.New("sub not string"))
	}

	slog.InfoContext(ctx, "End Check token")
	return id, nil
}
