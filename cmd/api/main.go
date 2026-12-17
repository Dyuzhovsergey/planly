package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Dyuzhovsergey/planly/internal/auth"
	"github.com/Dyuzhovsergey/planly/internal/avatar"
	"github.com/Dyuzhovsergey/planly/internal/birthday"
	"github.com/Dyuzhovsergey/planly/internal/config"
	"github.com/Dyuzhovsergey/planly/internal/event"
	"github.com/Dyuzhovsergey/planly/internal/httpapi"
	"github.com/Dyuzhovsergey/planly/internal/note"
	"github.com/Dyuzhovsergey/planly/internal/oauth"
	"github.com/Dyuzhovsergey/planly/internal/platform/postgres"
	"github.com/Dyuzhovsergey/planly/internal/platform/yandexmail"
	"github.com/Dyuzhovsergey/planly/internal/recurrence"
	"github.com/Dyuzhovsergey/planly/internal/reminders"
	"github.com/Dyuzhovsergey/planly/internal/task"
)

const shutdownTimeout = 5 * time.Second

func main() {
	if err := run(); err != nil {
		slog.Error("API stopped with an error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	appConfig, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	database, err := postgres.Open(context.Background(), appConfig.DatabaseURL)
	if err != nil {
		return fmt.Errorf("open database pool: %w", err)
	}
	defer database.Close()

	authRepository := postgres.NewAuthRepository(database)
	var mailer auth.CodeSender
	if email, password := os.Getenv("PLANLY_YANDEX_EMAIL"), os.Getenv("PLANLY_YANDEX_APP_PASSWORD"); email != "" || password != "" {
		mailer, err = yandexmail.New(email, password)
		if err != nil {
			slog.Warn("email registration disabled: check Yandex mail configuration")
			mailer = nil
		}
	} else {
		slog.Warn("email registration disabled: sender not configured")
	}
	authService, err := auth.NewServiceWithMail(authRepository, mailer)
	if err != nil {
		return fmt.Errorf("create authentication service: %w", err)
	}
	taskRepository := postgres.NewTaskRepository(database)
	taskService := task.NewService(taskRepository)
	eventService := event.NewService(postgres.NewEventRepository(database))
	birthdayService := birthday.NewService(postgres.NewBirthdayRepository(database))
	recurrenceService := recurrence.NewService(postgres.NewRecurrenceRepository(database))
	signalContext, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for {
			if err := authRepository.PurgeDeletedAccounts(signalContext); err != nil && signalContext.Err() == nil {
				slog.Error("account purge failed")
			}
			if err := authRepository.PurgeRegistrations(signalContext); err != nil && signalContext.Err() == nil {
				slog.Error("registration cleanup failed")
			}
			select {
			case <-signalContext.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	var pushRegistrations httpapi.PushRegistrations
	if path := os.Getenv("PLANLY_FCM_CREDENTIALS_FILE"); path != "" {
		sender, err := reminders.NewFCM(path)
		if err != nil {
			return fmt.Errorf("configure Firebase push: %w", err)
		}
		store := postgres.NewPushRepository(database)
		pushRegistrations = store
		worker := reminders.Worker{
			Planner: reminders.Planner{Events: eventService, Birthdays: birthdayService, Occurrences: recurrenceService, Leads: store},
			Store:   store,
			Sender:  sender,
		}
		done := make(chan struct{})
		go func() { defer close(done); worker.Run(signalContext) }()
		defer func() { stop(); <-done }()
	}

	var oauthService *oauth.Service
	if appConfig.OAuth.ClientID != "" {
		oauthService = oauth.NewService(postgres.NewOAuthRepository(database), appConfig.OAuth)
	}
	server := &http.Server{
		Addr: appConfig.HTTPAddr,
		Handler: httpapi.NewRouter(httpapi.Dependencies{
			OAuth:      oauthService,
			Recurrence: recurrenceService,
			Push:       pushRegistrations,
			Avatars:    avatar.NewService(postgres.NewAvatarRepository(database)),
			Database:   database,
			Auth:       authService,
			Tasks:      taskService,
			Events:     eventService,
			Birthdays:  birthdayService,
			Notes:      note.NewService(postgres.NewNoteRepository(database)),
			AuthConfig: httpapi.AuthConfig{
				AllowedOrigin: appConfig.AppOrigin,
				BehindCaddy:   os.Getenv("PLANLY_BEHIND_CADDY") == "true",
				CookieSecure:  appConfig.CookieSecure,
			},
		}),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErrors := make(chan error, 1)
	go func() {
		slog.Info("starting HTTP server", "address", appConfig.HTTPAddr)
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("serve HTTP: %w", err)
	case <-signalContext.Done():
		slog.Info("shutting down HTTP server")
	}

	shutdownContext, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownContext); err != nil {
		return fmt.Errorf("shutdown HTTP server: %w", err)
	}

	if err := <-serverErrors; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve HTTP: %w", err)
	}

	slog.Info("HTTP server stopped")
	return nil
}
