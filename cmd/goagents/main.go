package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"llm4edu/goagents/internal/api"
	"llm4edu/goagents/internal/config"
	"llm4edu/goagents/internal/llm"
	"llm4edu/goagents/internal/studyplan"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	defaults := studyplan.Defaults{
		Language:     cfg.Defaults.Language,
		Duration:     cfg.Defaults.Duration,
		UnknownValue: cfg.Defaults.UnknownValue,
	}

	client, err := llm.NewOpenAIClient(cfg.OpenAI.APIKey, cfg.OpenAI.BaseURL, cfg.OpenAI.Model, cfg.OpenAI.Temperature, defaults)
	if err != nil {
		log.Fatal(err)
	}

	service := studyplan.NewService(client)
	server := api.NewServer(service, api.PretestLimits{
		DefaultCount: cfg.Pretest.DefaultCount,
		MaxCount:     cfg.Pretest.MaxCount,
	})

	httpServer := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:           server.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("goagents server listening on %s", httpServer.Addr)
	if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
