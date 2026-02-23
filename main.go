package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path"
	"syscall"
	"time"

	"github.com/gin-gonic/autotls"
	"github.com/gin-gonic/gin"
)

const logDirectory = "logs"
const logPrefix = ""
const logSuffix = ""
const logExtension = ".txt"

func setLoggingFormat(param gin.LogFormatterParams) string {
	if param.ErrorMessage == "" {
		param.ErrorMessage = "none"
	}
	return fmt.Sprintf(
		"%s - [%s] \"%s Path: \"%s\" | Protocol: \"%s\" | Response: %d | Latency: %dµs | Request Agent: \"%s\" | Error: %s\"\n",
		param.ClientIP,
		param.TimeStamp.Format(time.RFC1123),
		param.Method,
		param.Path,
		param.Request.Proto,
		param.StatusCode,
		param.Latency.Microseconds(),
		param.Request.UserAgent(),
		param.ErrorMessage,
	)
}

func formatLogFileName() string {
	timestamp := time.Now().Format("2006-01-02-15-04-05")
	filename := fmt.Sprintf("%s%s%s%s", logPrefix, timestamp, logSuffix, logExtension)
	return path.Join(logDirectory, filename)
}

func main() {
	// Create context which listens for interrupt signal from operating system,
	// allowing the server to shut down gracefully.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Setup logging
	_ = os.Mkdir(logDirectory, fs.ModeDir)
	file, err := os.OpenFile(formatLogFileName(),
		os.O_RDWR|os.O_CREATE|os.O_APPEND,
		0666,
	)
	if err != nil {
		log.Panic(err)
	}
	defer func() { _ = file.Close() }()
	logger := log.New(file, "", 0)

	// Setup middleware pipeline
	router := gin.Default()

	// Adding logging middleware to a file.
	// Creating the router with gin.Default() means the default stdout output is
	// already in place.
	logConfig := gin.LoggerConfig{
		Formatter: setLoggingFormat,
		Output:    logger.Writer(),
	}
	router.Use(gin.LoggerWithConfig(logConfig))

	// If replacing gin.Default() with gin.New(), this would have to be uncommented:
	// router.Use(gin.Recovery())

	// Routing middleware
	router.GET(
		"/",
		func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{"message": time.Now().String()})
		},
	)

	config, err := loadConfig()
	if err != nil {
		logger.Panic(err)
	}
	thisAddress := fmt.Sprintf("localhost:%d", config.Port)
	server := &http.Server{
		Addr:              thisAddress,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Start server in child thread so that it won't prevent graceful shutdown.
	go func() {
		if config.HTTPS {
			err = autotls.Run(router, thisAddress)
		} else {
			err = server.ListenAndServe()
		}
		if err != nil && !errors.Is(http.ErrServerClosed, err) {
			log.Panic(err)
		}
	}()

	// Wait for interrupt signal
	<-ctx.Done()
	stop()
	log.Println(
		"Server shutting down with", server.ReadHeaderTimeout, "to finish work.\n"+
			"Press Ctrl+C to force shutdown now.",
	)

	ctx, cancel := context.WithTimeout(context.Background(), server.ReadHeaderTimeout)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Println("Server forced to shut down:", err)
	}

	log.Println("Server exiting.")
}
