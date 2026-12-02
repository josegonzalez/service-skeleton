package server

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-contrib/location"
	"github.com/gin-contrib/logger"
	"github.com/gin-contrib/requestid"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func getenv(key string, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		value = defaultValue
	}
	return value
}

func GetServer() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	gin.DebugPrintRouteFunc = func(httpMethod, absolutePath, handlerName string, nuHandlers int) {
		log.Debug().
			Str("http_method", httpMethod).
			Str("path", absolutePath).
			Str("handler_name", handlerName).
			Int("handler_count", nuHandlers).
			Msg("route")
	}

	middlewares := []gin.HandlerFunc{
		logger.SetLogger(
			logger.WithLogger(func(c *gin.Context, l zerolog.Logger) zerolog.Logger {
				return LoggerWithContext(c, l)
			}),
		),
		gin.Recovery(),
		location.Default(),
		requestid.New(),
		ContextRequestidMiddleware(),
	}
	r := gin.New()
	r.Use(middlewares...)
	return r
}

// ShutdownTimeout is how long in-flight requests have to finish once the
// server context is cancelled
const ShutdownTimeout = 5 * time.Second

// StartServer runs the server on the port from the PORT env var until it fails
func StartServer(r *gin.Engine) error {
	return StartServerWithContext(context.Background(), r)
}

// StartServerWithContext runs the server on the port from the PORT env var
// until it fails or ctx is cancelled. On cancellation it stops accepting new
// connections, waits up to ShutdownTimeout for in-flight requests and returns
// ctx.Err()
func StartServerWithContext(ctx context.Context, r *gin.Engine) error {
	port, err := strconv.Atoi(getenv("PORT", "5000"))
	if err != nil {
		return err
	}

	log.Debug().
		Int("port", port).
		Msg("listening")

	srv := &http.Server{
		Addr:    ":" + strconv.Itoa(port),
		Handler: r,
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return err
	}

	return ctx.Err()
}
