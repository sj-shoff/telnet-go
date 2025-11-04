package app

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"telnet-go/internal/client"
	"telnet-go/internal/config"
)

// App является Composition Root - собирает все зависимости
type App struct {
	config *config.Config
	client *client.TelnetClient
}

// New создает и инициализирует все зависимости приложения
func New(cfg *config.Config) *App {
	telnetClient := client.NewTelnetClient(cfg)
	return &App{
		config: cfg,
		client: telnetClient,
	}
}

// Run запускает приложение
func (a *App) Run() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	runErr := make(chan error, 1)

	go a.runWithContext(ctx, runErr)

	return a.waitForShutdown(cancel, runErr)
}

// runWithContext запускает приложение с контекстом
func (a *App) runWithContext(ctx context.Context, runErr chan<- error) {
	log.Printf("Starting telnet client to %s (timeout: %v)", a.config.Address(), a.config.Timeout)

	if err := a.client.Connect(ctx); err != nil {
		log.Printf("Connection failed: %v", err)
		runErr <- err
		return
	}
	defer a.client.Close()

	log.Printf("Connected to %s", a.config.Address())
	log.Printf("Press Ctrl+D to send EOF or Ctrl+C to exit")

	if err := a.client.Run(ctx, os.Stdin, os.Stdout); err != nil {
		if ctx.Err() != nil {
			runErr <- nil
		} else {
			runErr <- err
		}
		return
	}

	runErr <- nil
}

// waitForShutdown ожидает завершения приложения
func (a *App) waitForShutdown(cancel context.CancelFunc, runErr <-chan error) error {
	signalCh := make(chan os.Signal, 1)
	signal.Notify(signalCh, os.Interrupt, syscall.SIGTERM)

	select {
	case sig := <-signalCh:
		log.Printf("Received signal: %v. Initiating graceful shutdown...", sig)
		cancel()

		// Ждем завершения с таймаутом
		select {
		case err := <-runErr:
			if err != nil {
				log.Printf("Application finished with error: %v", err)
			} else {
				log.Printf("Application finished successfully")
			}
			return err
		case <-time.After(2 * time.Second):
			log.Printf("Graceful shutdown timeout exceeded")
			return context.DeadlineExceeded
		}

	case err := <-runErr:
		return err
	}
}
