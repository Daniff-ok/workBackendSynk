package main

import (
	"log/slog"
	"net/http"
	"os"

	"rndmBackend/internal/gateway"
	"rndmBackend/internal/handler"
	"rndmBackend/internal/repo"
	"rndmBackend/internal/service"

	"github.com/joho/godotenv"
	"github.com/lmittmann/tint"
)

func main() {
	loadEnv()

	logger := slog.New(tint.NewTextHandler(os.Stdout, &tint.Options{
        Level:      slog.LevelDebug,
	}))

	slog.SetDefault(logger)

	db := repo.GetDbConnection()

	loginHandler := handler.NewLoginHandler(service.NewLoginService(gateway.NewLogingateway(), repo.NewLoginRepo(db)))

	translateHandler := handler.NewTranslateHandler(service.NewTranslateService(gateway.NewTranslateGateway()))

	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/login", loginHandler.Login)
	mux.HandleFunc("POST /api/refresh", loginHandler.Refresh)

	mux.HandleFunc("POST /api/translate", translateHandler.Translate)

	mux.HandleFunc("GET /api/inventory", returnInventoryValueHandler)

	err := http.ListenAndServe("0.0.0.0:8080", mux)
	if err != nil {
		slog.Error("Server starting", "error: ", err)
	}
}

func loadEnv() {
	err := godotenv.Load()
	if err != nil {
		slog.Error("Ошибка загрузки .env файла")
	}
}
