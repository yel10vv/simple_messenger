package me

import (
	"context"
	"log"
	"net/http"

	"gitlab.com/Linkimania/Me/internal/server"
)

/*
import (
	"fmt"
	"log"
	"net/http"

	"gitlab.com/Linkimania/messenger/internal/api"
	"gitlab.com/Linkimania/messenger/internal/config"
	"gitlab.com/Linkimania/messenger/internal/oas"
	"gitlab.com/Linkimania/messenger/internal/repository"
	"gitlab.com/Linkimania/messenger/internal/token"
	"gitlab.com/Linkimania/messenger/internal/users"
	"gitlab.com/Linkimania/messenger/internal/utility"
)

var appName = "messenger"

func GetApp(pathCfg string) (http.Handler, int) {
	_, cfg, err := config.Read(appName, pathCfg)
	if err != nil {
		log.Fatal(err)
	}
	jwtT := token.NewJwtToken([]byte(cfg.Token.Secret), &utility.TimesProd{})
	repo := repository.NewRepository()
	userDB := users.NewUserRepository(repo)
	userHanlder := users.NewUserHanlder(userDB, nil)
	hanlder := api.NewHanlder(jwtT, userHanlder, nil, nil)
	securityHandler := api.NewSecurityHandler(jwtT)
	server, err := oas.NewServer(hanlder, securityHandler)
	if err != nil {
		log.Fatal(err)
	}
	return server, cfg.HTTP.Port
}

func Run() {

	server, portNumber := GetApp("./configs")
	port := fmt.Sprintf(":%v", portNumber)
	log.Printf("Start Server on %v port", port)
	http.ListenAndServe(port, server)
}
*/

func Run(config string) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	server := server.NewServer(ctx, config, "./configs", "./")
	if server == nil {
		log.Fatal("Exist error")
		return
	}
	port := ":8080"
	log.Printf("Start Server on %v port", port)
	err := http.ListenAndServe(port, server.Mux)
	if err != nil {
		log.Println("Server run", err)
	}
	server.Clear()
}
