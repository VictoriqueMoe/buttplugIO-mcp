package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/app"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hook"
	"github.com/VictoriqueMoe/buttplugIO-mcp/internal/hub"
)

const appName = "buttplug-mcp"

func main() {
	if err := run(os.Args[1:]); err != nil {
		slog.Error("buttplug-mcp stopped", "error", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	flags := flag.NewFlagSet(appName, flag.ExitOnError)
	intiface := flags.String("intiface", "ws://localhost:12345", "Intiface's address")
	listen := flags.String("listen", "127.0.0.1:6969", "where the first Claude window shares its connection with the others")
	finished := flags.Bool("finished", true, "buzz once when Claude finishes, harder each time it says you're absolutely right")
	needsYou := flags.Bool("needs-you", true, "buzz twice when Claude needs you")
	strength := flags.Float64("strength", 0.5, "strength of hook buzzes, from 0 to 1")
	buzz := flags.Duration("buzz", time.Second, "length of one hook buzz")
	climb := flags.Float64("climb", 0.1, "strength added each time Claude says you're absolutely right")
	_ = flags.Parse(args)

	if *strength < 0 || *strength > 1 {
		return fmt.Errorf("-strength %v is outside 0 to 1", *strength)
	}
	if *climb < 0 {
		return fmt.Errorf("-climb %v is below 0", *climb)
	}
	if *buzz <= 0 {
		return fmt.Errorf("-buzz %v is not above 0", *buzz)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("find your home folder: %w", err)
	}
	settings := hook.Settings{Finished: *finished, NeedsYou: *needsYou, Strength: *strength, Buzz: *buzz, Climb: *climb, Projects: filepath.Join(home, ".claude", "projects")}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	seat := &app.Seat{Address: *listen, Build: func() (*hub.Hub, *hook.Manager) {
		h := hub.New(*intiface, appName)
		return h, hook.New(h, settings)
	}}
	if _, err := seat.Take(); err != nil {
		slog.Error("share the Intiface connection, trying again when needed", "error", err)
	}

	return errors.Join(seat.Relay(ctx, os.Stdin, os.Stdout), seat.Leave())
}
