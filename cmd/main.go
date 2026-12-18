package main

import (
	"errors"
	"log"
	"net/http"
	"time"

	"gyarb_1/internal/api"
	"gyarb_1/internal/metering"
	"gyarb_1/internal/openai"
)

const (
	serverAddress = ":8080"
	resultStore   = "data/180run_res/metering.jsonl"
	keyFile       = "GPT_KEY.txt"
)

func main() {
	key, err := openai.LoadAPIKey(keyFile)
	if err != nil && !errors.Is(err, openai.ErrNoAPIKey) {
		log.Fatal(err)
	}
	if errors.Is(err, openai.ErrNoAPIKey) {
		log.Printf("OpenAI key not configured yet; add it to %s", keyFile)
	}
	store, err := metering.OpenStore(resultStore)
	if err != nil {
		log.Fatal(err)
	}
	client := openai.NewClient(key)
	server := &http.Server{
		Addr: serverAddress, Handler: api.NewHandler(client, store).Routes(),
		ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second,
		WriteTimeout: 2 * time.Hour, IdleTimeout: 2 * time.Minute,
	}
	log.Printf("Gyarb_1 listening on %s (store %s)", serverAddress, resultStore)
	log.Fatal(server.ListenAndServe())
}
