package main

import (
	"llmgateway/internal/config"
	"llmgateway/internal/httpserver"
	"llmgateway/internal/llm"
	"log"
)

func main() {
	cfg := getConfig()
	client := createOpenAiClient(cfg)
	createHttpClient(cfg, client)
}

func createOpenAiClient(cfg *config.Config) *llm.OpenAIClient {
	client := llm.NewOpenAIClient(cfg.OpenAIAPIKey)
	log.Println("Client for OpenAI created")
	return client
}

func getConfig() *config.Config {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("load config failed", err)
	} else {
		log.Println("load config")
	}
	return cfg
}

func createHttpClient(cfg *config.Config, client *llm.OpenAIClient) {
	var port = cfg.HTTPPort
	log.Printf("listening on port %s", port)

	server := httpserver.New(port, client)
	httpserver.Run(server)
}
