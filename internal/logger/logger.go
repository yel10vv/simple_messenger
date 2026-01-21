package logger

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"gitlab.com/Linkimania/Me/internal/auth"
	"gitlab.com/Linkimania/Me/internal/config"
	"gitlab.com/Linkimania/Me/internal/trace"
)

// logger
type LoggerHanlde struct {
	next slog.Handler
	file io.WriteCloser
}

func NewLoggerHandler(next slog.Handler, out io.WriteCloser) *LoggerHanlde {
	return &LoggerHanlde{
		next: next,
		file: out,
	}
}

func (lh *LoggerHanlde) Handle(ctx context.Context, r slog.Record) error {
	if traceId, ok := ctx.Value(trace.TraceId).(string); ok {
		r.AddAttrs(slog.String("traceID", traceId))
	}
	if userId, ok := ctx.Value(auth.UserID).(uint32); ok {
		r.AddAttrs(slog.Uint64("userID", uint64(userId)))
	}
	if idSender, ok := ctx.Value(idSenderKey).(uint32); ok {
		r.AddAttrs(slog.Uint64("idSender", uint64(idSender)))
	}
	if idRecipient, ok := ctx.Value(idRecipientKey).(uint32); ok {
		r.AddAttrs(slog.Uint64("idRecipient", uint64(idRecipient)))
	}
	if idChat, ok := ctx.Value(idChatKey).(uint32); ok {
		r.AddAttrs(slog.Uint64("idChat", uint64(idChat)))
	}
	if text, ok := ctx.Value(textKey).(string); ok {
		r.AddAttrs(slog.String("text", text))
	}
	if username, ok := ctx.Value(usernameKey).(string); ok {
		r.AddAttrs(slog.String("username", username))
	}
	if email, ok := ctx.Value(emailKey).(string); ok {
		r.AddAttrs(slog.String("email", email))
	}
	if password, ok := ctx.Value(passwordKey).(string); ok {
		r.AddAttrs(slog.String("password", password))
	}
	if passwordHash, ok := ctx.Value(passwordHashKey).(string); ok {
		r.AddAttrs(slog.String("passwordHash", passwordHash))
	}
	if avatar, ok := ctx.Value(avatarKey).(string); ok {
		r.AddAttrs(slog.String("avatar", avatar))
	}
	return lh.next.Handle(ctx, r)
}

func (lh *LoggerHanlde) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &LoggerHanlde{next: lh.next.WithAttrs(attrs)}
}

func (lh *LoggerHanlde) WithGroup(name string) slog.Handler {
	return &LoggerHanlde{next: lh.next.WithGroup(name)}
}

func (lh *LoggerHanlde) Enabled(ctx context.Context, rec slog.Level) bool {
	return lh.next.Enabled(ctx, rec)
}

func LoggerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		timeLogger := slog.With(slog.String("method", r.Method),
			slog.String("url", r.URL.Path),
			slog.String("user_agent", r.UserAgent()))

		timeLogger.InfoContext(r.Context(), "Start request")

		start := time.Now()
		next.ServeHTTP(w, r)
		end := time.Since(start)
		if end > time.Millisecond*500 {
			timeLogger.WarnContext(r.Context(), "Slow request", "time request", end.Milliseconds())
		} else {
			timeLogger.InfoContext(r.Context(), "Finish request", "time request", end.Milliseconds())
		}
	})
}

func Init(cfg *config.Config, prefPath string) (*LoggerHanlde, error) {
	var Level slog.Level
	switch cfg.Logger.Level {
	case "INFO":
		Level = slog.LevelInfo
	case "DEBUG":
		Level = slog.LevelDebug
	default:
		return nil, errors.New("uncorrect level logger")
	}

	var out io.WriteCloser
	switch cfg.Logger.Type {
	case "stdout":
		out = os.Stdout
	case "file":
		file, err := os.Create(prefPath + cfg.Path.Log)
		if err != nil {
			return nil, err
		}
		out = file
	default:
		return nil, errors.New("uncorrect type logger")
	}

	logger := slog.NewJSONHandler(out, &slog.HandlerOptions{
		Level: Level,
	})
	handleLogger := NewLoggerHandler(logger, out)

	return handleLogger, nil
}

func (lh *LoggerHanlde) Clear() {
	_ = lh.file.Close()
}

// error
type errorContext struct {
	err error
	ctx context.Context
}

func (e *errorContext) Unwrap() error {
	slog.Debug("Punk")
	return e.err
}

// logger Keys
type Key int

const (
	idSenderKey Key = iota + 1
	idRecipientKey
	idChatKey
	textKey
	usernameKey
	emailKey
	passwordKey
	passwordHashKey
	avatarKey
)

func (e *errorContext) Error() string {
	return e.err.Error()
}

func WrapError(ctx context.Context, err error) error {
	return &errorContext{
		err: err,
		ctx: ctx,
	}
}

func ErrorCtx(ctx context.Context, err error) context.Context {
	var e *errorContext
	if errors.As(err, &e) {
		return e.ctx
	}
	slog.ErrorContext(ctx, "error without context")
	return ctx
}

// fields
func WithLogRecipientID(ctx context.Context, idRecipient uint32) context.Context {
	return context.WithValue(ctx, idRecipientKey, idRecipient)
}

func WithLogSenderID(ctx context.Context, idSender uint32) context.Context {
	return context.WithValue(ctx, idSenderKey, idSender)
}

func WithLogChatID(ctx context.Context, idChat uint32) context.Context {
	return context.WithValue(ctx, idChatKey, idChat)
}

func WithLogText(ctx context.Context, text string) context.Context {
	return context.WithValue(ctx, textKey, text)
}

func WithLogUsername(ctx context.Context, username string) context.Context {
	return context.WithValue(ctx, usernameKey, username)
}

func WithLogEmail(ctx context.Context, email string) context.Context {
	if len(email) > 4 {
		email = strings.Repeat("*", 4) + email[4:]
	}
	return context.WithValue(ctx, emailKey, email)
}

func WithLogPassword(ctx context.Context, password string) context.Context {
	if len(password) > 4 {
		password = strings.Repeat("*", 4) + password[4:]
	}
	return context.WithValue(ctx, passwordKey, password)
}

func WithLogPasswordHash(ctx context.Context, password string) context.Context {
	if len(password) > 8 {
		password = strings.Repeat("*", 8) + password[4:]
	}
	return context.WithValue(ctx, passwordHashKey, password)
}

func WithLogAvatar(ctx context.Context, avatar string) context.Context {
	return context.WithValue(ctx, avatarKey, avatar)
}
