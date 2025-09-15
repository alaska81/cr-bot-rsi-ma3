package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"
	"time"

	"cr-bot-rsi-ma3/internal/app"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	app, err := app.New(ctx)
	if err != nil {
		log.Panic(err)
	}

	if err := app.Run(ctx); err != nil {
		log.Panic(err)
	}

	<-ctx.Done()

	time.Sleep(time.Second)
}
