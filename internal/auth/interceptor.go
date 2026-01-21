package auth

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"gitlab.com/Linkimania/Me/internal/utility"
)

func GetIdFromContext(r *http.Request) (uint32, error) {
	userId, _ := r.Context().Value(AuthUserId).(string)
	id, err := strconv.ParseUint(userId, 10, 32)
	if err != nil {
		return 0, err
	}
	return uint32(id), nil
}

type DBMock interface {
	QueryRow(query string, args ...any) *sql.Row
}

func CheckExistUser(ctx context.Context, db DBMock, id uint32) error {
	var idFind int64
	err := db.QueryRow(`SELECT id FROM users WHERE id = $1;`, id).Scan(&idFind)
	return err
}

type keyType string

const UserID keyType = "userId"

func InterceptorMiddleware(next http.Handler, db DBMock) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slog.InfoContext(r.Context(), "InterceptorMiddleware",
			slog.String("url", r.URL.Path),
		)
		isACL := CheckACL(r.URL.Path)
		if isACL {
			next.ServeHTTP(w, r)
			return
		}
		id, err := GetIdFromContext(r)
		if err != nil {
			slog.ErrorContext(r.Context(), "Bad id:"+err.Error())
			utility.SendError(w, http.StatusUnauthorized, "")
			return
		}
		err = CheckExistUser(r.Context(), db, id)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				http.Redirect(w, r, "/logout", http.StatusFound)
				return
			}
			slog.ErrorContext(r.Context(), "DB error: "+err.Error())
			utility.SendError(w, http.StatusUnauthorized, "")
			return
		}
		r = r.WithContext(context.WithValue(r.Context(), UserID, id))
		next.ServeHTTP(w, r)
	})
}
