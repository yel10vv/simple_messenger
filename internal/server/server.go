package server

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/redis/go-redis/v9"
	"gitlab.com/Linkimania/Me/internal/auth"
	"gitlab.com/Linkimania/Me/internal/cash"
	"gitlab.com/Linkimania/Me/internal/chats"
	"gitlab.com/Linkimania/Me/internal/config"
	"gitlab.com/Linkimania/Me/internal/filestorage"
	"gitlab.com/Linkimania/Me/internal/logger"
	"gitlab.com/Linkimania/Me/internal/templates"
	"gitlab.com/Linkimania/Me/internal/token"
	"gitlab.com/Linkimania/Me/internal/trace"
	"gitlab.com/Linkimania/Me/internal/users"
	"gitlab.com/Linkimania/Me/internal/utility"

	_ "github.com/jackc/pgx/v5/stdlib"
)

type MeServer struct {
	Mux     http.Handler
	version string
	db      *sql.DB
	conn    *redis.Client
	logger  *logger.LoggerHanlde
}

func NewServer(ctx context.Context, appName string, pathCfg string, prefPath string) *MeServer {
	//config
	_, cfg, err := config.Read(appName, pathCfg)
	if err != nil {
		log.Fatal(err)
	}

	//logger
	loggerHanlde, err := logger.Init(cfg, prefPath)
	if err != nil {
		log.Fatal(err)
	}
	slog.SetDefault(slog.New(loggerHanlde))

	//template
	tmplSt, err := templates.NewTemplateStorage(prefPath + cfg.Path.Template)
	if err != nil {
		log.Fatal("New Server. NewTemplateStorage.", err)
		return nil
	}

	//S3
	cfgS3 := aws.Config{
		Credentials:  credentials.NewStaticCredentialsProvider(cfg.S3.Access, cfg.S3.Secret, ""),
		BaseEndpoint: aws.String(cfg.S3.Host),
		Region:       *aws.String("us-east-1"),
	}
	client := s3.NewFromConfig(cfgS3, func(o *s3.Options) {
		o.UsePathStyle = true
	})
	s3Storage := filestorage.NewS3Storage(client, cfg.S3.Bucket)
	err = s3Storage.CreateBucket(context.TODO(), cfg.S3.Bucket)
	if err != nil {
		log.Fatal("Problem create bucket", err)
	}

	err = LoadDefaultAvatar(s3Storage, prefPath+cfg.Path.Image)
	if err != nil {
		log.Fatal("Error upload avatar: ", err)
	}

	//jwtToken
	jwtT := token.NewJwtToken([]byte(cfg.Token.Secret), &utility.TimesProd{})

	//sql
	urlSql := fmt.Sprintf("postgres://%s:%s@%s/%v?sslmode=disable", cfg.DB.Username, cfg.DB.Password, cfg.DB.Host, cfg.DB.Database)
	log.Println(urlSql)
	db, err := sql.Open("pgx", urlSql)
	if err != nil {
		log.Fatal("SQL connect fatal.", err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal("Ping fatal.", err)
	}

	//redis
	conn := redis.NewClient(&redis.Options{
		Addr:     cfg.Redis.Host,
		Username: cfg.Redis.Username,
		Password: cfg.Redis.Password,
		DB:       0,
	})
	_, err = conn.Ping(context.Background()).Result()
	if err != nil {
		log.Fatal("Ping redis fatat: ", err)
	}
	cash := cash.NewCashDB(conn)
	// Cackes
	//users
	userDb := users.NewUserRepository(db, cash)
	userUseCase := users.NewUserUseCase(userDb, s3Storage, jwtT)
	userHanlder := *users.NewUserHanlder(userUseCase, tmplSt)
	//chats
	wsChat := chats.NewChatWS()
	chatDB := chats.NewChatRepository(db, chats.NewChatDB())
	messageDB := chats.NewMessageRepository(db, chats.NewMessageDB())
	chatCreator := chats.NewCreaterObject(userDb, chatDB, messageDB, wsChat)
	chatUserCase := chats.NewChatUseCase(chatDB, messageDB, userDb, wsChat, chatCreator)
	chatHanlder := chats.NewChatHanlder(chatUserCase, tmplSt)

	//for tests
	if cfg.Version.Name != "test" {
		err = usersForTest(userDb)
		if err != nil {
			log.Fatal("Add users error: ", err)
		}
	}

	//Handlers
	mux := http.NewServeMux()
	//users page
	mux.HandleFunc("/", userHanlder.Index) // редирект на главную страницу пользователя если есть авторизация, иначе на страницу авторизации
	mux.HandleFunc("GET /registration", userHanlder.GetRegistration)
	mux.HandleFunc("GET /sign", userHanlder.Sign)
	mux.HandleFunc("GET /profile", userHanlder.GetOwnProfile)
	mux.HandleFunc("GET /profile/{username}", userHanlder.SearchUser)
	//user api
	mux.HandleFunc("POST /api/registration", userHanlder.PostRegistration)
	mux.HandleFunc("POST /api/sign", userHanlder.PostSign)
	mux.HandleFunc("DELETE /api/profile", userHanlder.DeleteProfile)
	mux.HandleFunc("/logout", userHanlder.Logout)
	mux.HandleFunc("PUT /api/profile/username", userHanlder.PutProfileUsername)
	mux.HandleFunc("PUT /api/profile/email", userHanlder.PutProfileEmail)
	mux.HandleFunc("PUT /api/profile/password", userHanlder.PutProfilePassword)
	mux.HandleFunc("GET /api/image/{imageName}", userHanlder.GetImage)
	mux.HandleFunc("POST /api/image", userHanlder.PutImage)
	mux.HandleFunc("/test", test)
	//chats page
	mux.HandleFunc("GET /chats/", chatHanlder.GetPageChats)
	//chats api
	mux.HandleFunc("GET /api/chats/list", chatHanlder.GetListChats)
	mux.HandleFunc("GET /api/chats/{idChat}/messages", chatHanlder.GetListMessages)
	mux.HandleFunc("POST /api/chats/{idChat}/message", chatHanlder.SendMessageHandler)
	mux.HandleFunc("/ws", wsChat.WSHandler)

	//interceptor
	incepMux := auth.InterceptorMiddleware(mux, db)
	//auth
	authMux := auth.AuthMiddleware(incepMux, jwtT)
	//logger
	loggerMux := logger.LoggerMiddleware(authMux)

	//trace
	traceMux := trace.TraceMiddleware(loggerMux)

	// main page
	gnr := http.NewServeMux()
	gnr.Handle("/", traceMux)

	//static
	fileServer := http.FileServer(http.Dir("./web/static"))
	gnr.Handle("/static/", http.StripPrefix("/static", fileServer))

	//for test
	if cfg.Version.Name == "test" {
		gnr.Handle("GET /clear", Clear(db, conn))
	}

	//New MeServer
	server := &MeServer{
		Mux:     gnr,
		db:      db,
		conn:    conn,
		version: cfg.Version.Name,
		logger:  loggerHanlde,
	}
	return server
}

func Clear(db *sql.DB, conn *redis.Client) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, err := db.Exec("TRUNCATE TABLE users RESTART IDENTITY CASCADE;")
		if err != nil {
			log.Println("Clear error TEST:", err)

		}
		_, err = db.Exec("TRUNCATE TABLE chats RESTART IDENTITY CASCADE;")
		if err != nil {
			log.Println("Clear error TEST:", err)
		}
		err = conn.FlushDB(context.Background()).Err()
		if err != nil {
			log.Println("Clear error TEST:", err)
		}
	})
}

func (m *MeServer) Clear() {
	if m.version == "test" {
		_, err := m.db.Exec("TRUNCATE TABLE users RESTART IDENTITY CASCADE;")
		if err != nil {
			slog.Error("Errod clear DB users test")
		}
		_, err = m.db.Exec("TRUNCATE TABLE chats RESTART IDENTITY CASCADE;")
		if err != nil {
			slog.Error("Errod clear DB chats test")
		}

		err = m.conn.FlushDB(context.Background()).Err()
		if err != nil {
			slog.Error("Errod redis clear test")
		}
	}
	_ = m.db.Close()
	m.logger.Clear()
	slog.Debug("Clear res")
}

func test(w http.ResponseWriter, r *http.Request) {

}

func usersForTest(db *users.UserRepository) error {

	_, err := db.NewUser(context.Background(), "Genad", "Geand@mai.ru", []byte("q"))
	if err != nil {
		if err != users.ErrExistUser {
			return err
		}
	}
	err = db.ChangeImage(context.Background(), 1, "123.png")
	return err
}

func LoadDefaultAvatar(s3Storage *filestorage.S3Storage, pathImage string) error {
	fileName := pathImage + "/avatar.jpg"
	file, err := os.Open(fileName)
	if err != nil {
		return err
	}
	err = s3Storage.PutObject(context.TODO(), "avatar.jpg", file, "0")
	return err
}
