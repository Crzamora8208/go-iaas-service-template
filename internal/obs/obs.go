package obs

import (
	"os"
	"strings"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// Init initializes standardized observability/logging.
// It configures zerolog based on env (LOG_LEVEL) and sets sane defaults.
func Init() {
	// Default to UTC timestamps
	zerolog.TimestampFunc = func() time.Time { return time.Now().UTC() }

	// Level
	levelStr := strings.ToLower(strings.TrimSpace(os.Getenv("LOG_LEVEL")))
	switch levelStr {
	case "debug":
		zerolog.SetGlobalLevel(zerolog.DebugLevel)
	case "info", "":
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
	case "warn", "warning":
		zerolog.SetGlobalLevel(zerolog.WarnLevel)
	case "error":
		zerolog.SetGlobalLevel(zerolog.ErrorLevel)
	default:
		zerolog.SetGlobalLevel(zerolog.InfoLevel)
	}

	// Use console writer locally if TTY, otherwise JSON to stdout
	cw := zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339}
	log.Logger = zerolog.New(cw).With().Timestamp().Logger()
}

// Logger returns a component-scoped zerolog.Logger.
// Common usage: Logger("assets", "main")
func Logger(service, component string) zerolog.Logger {
	return log.Logger.With().Str("service", service).Str("component", component).Logger()
}

// IsDebugEnabled indicates whether debug logging mode is active.
func IsDebugEnabled() bool {
	return zerolog.GlobalLevel() == zerolog.DebugLevel || strings.EqualFold(strings.TrimSpace(os.Getenv("LOG_LEVEL")), "debug")
}
