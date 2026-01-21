package users

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-playground/validator/v10"
	"gitlab.com/Linkimania/Me/internal/auth"
	"gitlab.com/Linkimania/Me/internal/logger"

	"gitlab.com/Linkimania/Me/internal/utility"
)

type UserTS interface {
	Render(ctx context.Context, w http.ResponseWriter, tmplName string, data map[string]any)
}

type UserUC interface {
	CreateUser(ctx context.Context, userInput *NewUserInput) (string, error)
	Login(ctx context.Context, userInput *SignUserInput) (string, error)
	Profile(ctx context.Context, id uint32) (*User, error)
	ChangeUsername(ctx context.Context, id uint32, username string) (*User, error)
	ChangeEmail(ctx context.Context, id uint32, email string) (*User, error)
	ChangePassword(ctx context.Context, id uint32, password string) error
	Delete(ctx context.Context, id uint32) error
	GetImage(ctx context.Context, imageName string) ([]byte, error)
	ChangeAvatar(ctx context.Context, id uint32, data io.Reader) (string, error)
	Search(ctx context.Context, username string) (*User, error)
}

type UserHanlder struct {
	tS     UserTS
	userUC UserUC
}

func NewUserHanlder(userUC UserUC, ts UserTS) *UserHanlder {
	return &UserHanlder{
		userUC: userUC,
		tS:     ts,
	}
}

func (uh *UserHanlder) Index(w http.ResponseWriter, r *http.Request) {
	slog.InfoContext(r.Context(), "Index")

	http.Redirect(w, r, "/profile", http.StatusFound)
}

func (uh *UserHanlder) GetRegistration(w http.ResponseWriter, r *http.Request) {
	slog.InfoContext(r.Context(), "GetRegistration")

	uh.tS.Render(r.Context(), w, "register.html", nil)
}

func (uh *UserHanlder) Sign(w http.ResponseWriter, r *http.Request) {
	slog.InfoContext(r.Context(), "Sign")

	uh.tS.Render(r.Context(), w, "sign.html", nil)
}

func (uh *UserHanlder) PostRegistration(w http.ResponseWriter, r *http.Request) {
	slog.InfoContext(r.Context(), "Start PostRegistration")

	var req NewUserInput
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		slog.ErrorContext(r.Context(), "post registration json:"+err.Error())
		utility.SendError(w, http.StatusUnprocessableEntity, "")
		return
	}
	validate := validator.New(validator.WithRequiredStructEnabled())
	err = validate.Struct(req)
	if err != nil || !utility.ValidatePassword(req.Password) {
		if err == nil {
			err = errors.New("validate password")
		}
		slog.ErrorContext(r.Context(), "post registration Validate:"+err.Error())
		utility.SendError(w, http.StatusBadRequest, "")
		return
	}

	sessVal, err := uh.userUC.CreateUser(r.Context(), &req)
	if err != nil {
		if errors.Is(err, ErrExistUser) {
			slog.InfoContext(logger.ErrorCtx(r.Context(), err), "Error registraion:"+err.Error())
			utility.SendError(w, http.StatusConflict, "")
			return
		}
		if errors.Is(err, ErrExistEmail) {
			slog.InfoContext(logger.ErrorCtx(r.Context(), err), "Error registraion:"+err.Error())
			utility.SendError(w, http.StatusConflict, "")
			return
		}
		slog.ErrorContext(logger.ErrorCtx(r.Context(), err), "Error registraion:"+err.Error())
		utility.SendError(w, http.StatusUnprocessableEntity, "")
		return
	}

	cookie := &http.Cookie{
		Name:     "session",
		Value:    sessVal,
		Expires:  time.Now().Add(time.Hour).UTC(),
		Path:     "/",
		HttpOnly: true,
	}
	http.SetCookie(w, cookie)
	w.WriteHeader(http.StatusOK)
	slog.InfoContext(r.Context(), "End PostRegistration")
}

func (uh *UserHanlder) PostSign(w http.ResponseWriter, r *http.Request) {
	slog.InfoContext(r.Context(), "Start PostSign")

	var req SignUserInput
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		slog.ErrorContext(r.Context(), "post sign json:"+err.Error())
		utility.SendError(w, http.StatusUnprocessableEntity, "")
		return
	}

	sessVal, err := uh.userUC.Login(r.Context(), &req)
	if err != nil {
		if errors.Is(err, ErrNotExistUser) {
			slog.InfoContext(logger.ErrorCtx(r.Context(), err), "Error sign:"+err.Error())
			utility.SendError(w, http.StatusUnauthorized, "")
			return
		}
		if errors.Is(err, ErrPassInvalid) {
			slog.InfoContext(logger.ErrorCtx(r.Context(), err), "Error sign:"+err.Error())
			utility.SendError(w, http.StatusUnauthorized, "")
			return
		}
		slog.ErrorContext(logger.ErrorCtx(r.Context(), err), "Error sign:"+err.Error())
		utility.SendError(w, http.StatusUnprocessableEntity, "")
		return
	}

	cookie := &http.Cookie{
		Name:     "session",
		Value:    sessVal,
		Expires:  time.Now().Add(time.Hour).UTC(),
		Path:     "/",
		HttpOnly: true,
	}
	http.SetCookie(w, cookie)
	w.WriteHeader(http.StatusOK)
	slog.InfoContext(r.Context(), "End PostSign")
}

func (uh *UserHanlder) Logout(w http.ResponseWriter, r *http.Request) {
	slog.InfoContext(r.Context(), "Logout")

	coockie := &http.Cookie{
		Name:     "session",
		Value:    "",
		Expires:  time.Now().Add(-24 * time.Hour).UTC(),
		Path:     "/",
		HttpOnly: true,
	}
	http.SetCookie(w, coockie)
	http.Redirect(w, r, "/sign", http.StatusFound)
}

func (uh *UserHanlder) GetOwnProfile(w http.ResponseWriter, r *http.Request) {
	slog.InfoContext(r.Context(), "Start GetOwnProfile")

	id, _ := auth.GetIdFromContext(r)
	user, err := uh.userUC.Profile(r.Context(), id)
	if err != nil {
		slog.ErrorContext(logger.ErrorCtx(r.Context(), err), "Error GetOwnProfile:"+err.Error())
		if errors.Is(err, ErrNotExistUser) {
			//utility.SendError(w, http.StatusUnprocessableEntity, "")
			http.Redirect(w, r, "/logout", http.StatusFound)
			return
		}
		utility.SendError(w, http.StatusInternalServerError, "")
		return
	}
	data := make(map[string]any)
	data["Username"] = user.Username
	data["Email"] = user.Email
	data["Avatar"] = "/api/image/" + user.Image
	uh.tS.Render(r.Context(), w, "myProfile.html", data)
	slog.InfoContext(r.Context(), "End GetOwnProfile")
}

func (uh *UserHanlder) PutProfileUsername(w http.ResponseWriter, r *http.Request) {
	slog.InfoContext(r.Context(), "Start PutProfileUsername")

	id, _ := auth.GetIdFromContext(r)
	var req PutUserUsername
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		slog.ErrorContext(r.Context(), fmt.Sprintf("Error put username json %v", err))
		utility.SendError(w, http.StatusUnprocessableEntity, "")
		return
	}
	validate := validator.New(validator.WithRequiredStructEnabled())
	err = validate.Struct(req)
	if err != nil {
		slog.ErrorContext(r.Context(), fmt.Sprintf("Error put username validate %v", err))
		utility.SendError(w, http.StatusBadRequest, "")
		return
	}

	user, err := uh.userUC.ChangeUsername(r.Context(), id, req.Username)
	if err != nil {
		if errors.Is(err, ErrExistUser) {
			slog.InfoContext(logger.ErrorCtx(r.Context(), err), "Error put username:"+err.Error())
			utility.SendError(w, http.StatusConflict, "")
			return
		}
		slog.ErrorContext(logger.ErrorCtx(r.Context(), err), "Error put username:"+err.Error())
		utility.SendError(w, http.StatusUnprocessableEntity, "")
		return
	}

	ans := &UserProfileResp{
		Username: user.Username,
	}
	resp := &UserResp{
		User: ans,
	}
	utility.SendData(r.Context(), w, resp)
	slog.InfoContext(r.Context(), "End PutProfileUsername")
}

func (uh *UserHanlder) PutProfileEmail(w http.ResponseWriter, r *http.Request) {
	slog.InfoContext(r.Context(), "Start PutProfileEmail")

	id, _ := auth.GetIdFromContext(r)
	var req PutUserEmail
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		slog.ErrorContext(r.Context(), fmt.Sprintf("Error put email json %v", err))
		utility.SendError(w, http.StatusUnprocessableEntity, "")
		return
	}
	validate := validator.New(validator.WithRequiredStructEnabled())
	err = validate.Struct(req)
	if err != nil {
		slog.ErrorContext(r.Context(), fmt.Sprintf("Error put email validate %v", err))
		utility.SendError(w, http.StatusBadRequest, "")
		return
	}

	user, err := uh.userUC.ChangeEmail(r.Context(), id, req.Email)
	if err != nil {
		if errors.Is(err, ErrExistEmail) {
			slog.InfoContext(logger.ErrorCtx(r.Context(), err), "Error put email:"+err.Error())
			utility.SendError(w, http.StatusConflict, "")
			return
		}
		slog.ErrorContext(logger.ErrorCtx(r.Context(), err), "Error put email:"+err.Error())
		utility.SendError(w, http.StatusUnprocessableEntity, "")
		return
	}
	ans := &UserProfileResp{
		Email: user.Email,
	}
	resp := &UserResp{
		User: ans,
	}
	utility.SendData(r.Context(), w, resp)
	slog.InfoContext(r.Context(), "End PutProfileEmail")
}

func (uh *UserHanlder) PutProfilePassword(w http.ResponseWriter, r *http.Request) {
	slog.InfoContext(r.Context(), "Start PutProfilePassword")

	id, _ := auth.GetIdFromContext(r)
	var req PutUserPassword
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		slog.ErrorContext(r.Context(), fmt.Sprintf("Error put password json %v", err))
		utility.SendError(w, http.StatusUnprocessableEntity, "")
		return
	}
	validate := validator.New(validator.WithRequiredStructEnabled())
	err = validate.Struct(req)
	if err != nil {
		slog.ErrorContext(r.Context(), fmt.Sprintf("Error put password validate1 %v", err))
		utility.SendError(w, http.StatusBadRequest, "")
		return
	}
	if !utility.ValidatePassword(req.Password) {
		slog.ErrorContext(r.Context(), fmt.Sprintf("Error put password validate2 %v", err))
		utility.SendError(w, http.StatusBadRequest, "")
		return
	}

	err = uh.userUC.ChangePassword(r.Context(), id, req.Password)
	if err != nil {
		slog.ErrorContext(logger.ErrorCtx(r.Context(), err), "Error put password:"+err.Error())
		utility.SendError(w, http.StatusUnprocessableEntity, "")
		return
	}
	slog.InfoContext(r.Context(), "End PutProfilePassword")
}

func (uh *UserHanlder) DeleteProfile(w http.ResponseWriter, r *http.Request) {
	slog.InfoContext(r.Context(), "DeleteProfile")

	id, _ := auth.GetIdFromContext(r)
	err := uh.userUC.Delete(r.Context(), id)
	if err != nil {
		slog.ErrorContext(logger.ErrorCtx(r.Context(), err), "Error delete profile:"+err.Error())
		utility.SendError(w, http.StatusUnprocessableEntity, "")
		return
	}
	http.Redirect(w, r, "/logout", http.StatusOK)
}

func (uh *UserHanlder) GetImage(w http.ResponseWriter, r *http.Request) {
	slog.InfoContext(r.Context(), "GetImage")

	imageName := r.PathValue("imageName")
	if imageName == "" {
		slog.ErrorContext(r.Context(), "Error empty image name")
		utility.SendError(w, http.StatusNotFound, "")
		return
	}

	data, err := uh.userUC.GetImage(r.Context(), imageName)
	if err != nil {
		slog.ErrorContext(logger.ErrorCtx(r.Context(), err), "Error get image:"+err.Error())
		utility.SendError(w, http.StatusUnprocessableEntity, "")
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	_, _ = w.Write(data)
}

func (uh *UserHanlder) PutImage(w http.ResponseWriter, r *http.Request) {
	slog.InfoContext(r.Context(), "Start PutImage")

	id, _ := auth.GetIdFromContext(r)
	_ = r.ParseMultipartForm(10 << 20)
	file, _, err := r.FormFile("image")
	if err != nil {
		slog.ErrorContext(r.Context(), "Error put image :"+err.Error())
		utility.SendError(w, http.StatusUnprocessableEntity, "")
		return
	}
	defer func() {
		_ = file.Close()
	}()

	newImage, err := uh.userUC.ChangeAvatar(r.Context(), id, file)
	if err != nil {
		slog.ErrorContext(logger.ErrorCtx(r.Context(), err), "Error put image:"+err.Error())
		utility.SendError(w, http.StatusUnprocessableEntity, "")
		return
	}
	ans := &UserProfileResp{
		Image: "/api/image/" + newImage,
	}
	resp := &UserResp{
		User: ans,
	}
	utility.SendData(r.Context(), w, resp)
	slog.InfoContext(r.Context(), "End PutImage")
}

func (uh *UserHanlder) SearchUser(w http.ResponseWriter, r *http.Request) {
	slog.InfoContext(r.Context(), "Start SearchUser")

	id, _ := auth.GetIdFromContext(r)
	user, err := uh.userUC.Profile(r.Context(), id)
	if err != nil {
		slog.ErrorContext(logger.ErrorCtx(r.Context(), err), "Error search user1:"+err.Error())
		utility.SendError(w, http.StatusUnprocessableEntity, "")
		return
	}

	data := make(map[string]any)
	data["Username"] = user.Username
	username := r.PathValue("username")
	userSearch, err := uh.userUC.Search(r.Context(), username)
	if err != nil {
		if errors.Is(err, ErrNotExistUser) {
			slog.InfoContext(logger.ErrorCtx(r.Context(), err), "Error search user2:"+err.Error())
			w.WriteHeader(http.StatusNotFound)
			uh.tS.Render(r.Context(), w, "userProfile404.html", data)
			return
		}
		slog.ErrorContext(logger.ErrorCtx(r.Context(), err), "Error search user2:"+err.Error())
		utility.SendError(w, http.StatusUnprocessableEntity, "")
		return
	}
	data["UsernameSearch"] = userSearch.Username
	data["AvatarSearch"] = "/api/image/" + userSearch.Image
	data["IDSearch"] = userSearch.Id
	uh.tS.Render(r.Context(), w, "userProfile.html", data)
	slog.InfoContext(r.Context(), "End SearchUser")
}
