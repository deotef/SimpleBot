package main

import (
	"flag"
	"log"
	tgClient "simplebot/clients/telegram"
	eventconsumer "simplebot/consumer/event_consumer"
	"simplebot/events/telegram"
	"simplebot/storage/files"
)

const (
	tgBotHost   = "api.telegram.org"
	storagePath = "storage"
	batchSize   = 100
)

func main() {
	t := mustToken()

	tgClient := tgClient.New(tgBotHost, t)

	eventsProcessor := telegram.New(tgClient, files.New(storagePath))

	log.Print("service started")

	consumer := eventconsumer.New(eventsProcessor, eventsProcessor, batchSize)

	if err := consumer.Start(); err != nil {
		log.Fatal("service is stopped", err)
	}
}

func mustToken() string {
	token := flag.String("tg-bot-token", "", "Token for acess to telegram bot")

	flag.Parse()

	if *token == "" {
		log.Fatal("token is not specified")
	}

	return *token
}
