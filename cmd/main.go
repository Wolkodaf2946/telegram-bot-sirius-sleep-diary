package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	bot "telegram-bot-sleep/internal/handlers"
	"telegram-bot-sleep/internal/repository"
	"telegram-bot-sleep/internal/service"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

const (
	sqliteStoragePath = "./data/data.db"
)

func main() {
	logrus.SetFormatter(new(logrus.JSONFormatter))

	err := godotenv.Load()
	if err != nil {
		logrus.Fatal("Error loading .env file")
	}

	botAPI, err := tgbotapi.NewBotAPI(os.Getenv("TELEGRAM_TOKEN"))
	if err != nil {
		logrus.Panic(err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := repository.NewSqliteDB(sqliteStoragePath)
	if err != nil {
		logrus.Fatalf("failed to initialize db: %s", err.Error())
	}

	repos := repository.NewRepository(db)
	services := service.NewService(repos, botAPI)
	handlers := bot.NewHandler(services, botAPI)

	logrus.Printf("The bot @%s is running", botAPI.Self.UserName)
	handlers.Start(ctx)
	// if os.Getenv("DEBUG") == "true" {
	// 	bot.Debug = true
	// } else {
	// 	bot.Debug = false
	// }

	// logrus.Info("Authorized on account %s", bot.Self.UserName)

}
