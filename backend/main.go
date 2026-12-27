package main

import (
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

// newRouter khai báo toàn bộ route của API.
func newRouter() *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), loggingMiddleware(), metricsMiddleware())

	// Metrics chỉ dành cho Prometheus nội bộ. Nginx KHÔNG proxy /metrics ra ngoài.
	r.GET("/metrics", metricsHandler())

	api := r.Group("/api")
	{
		api.GET("/health", healthHandler)
		api.GET("/stats", statsHandler)
		api.GET("/notes", listNotes)
		api.GET("/notes/:id", getNote)
		api.POST("/notes", createNote)
		api.PUT("/notes/:id", updateNote)
		api.DELETE("/notes/:id", deleteNote)
	}
	return r
}

func loggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		log.Printf(`%s %s -> %d (%s) ip=%s`, c.Request.Method, c.Request.URL.RequestURI(),
			c.Writer.Status(), time.Since(start).Round(time.Millisecond), c.ClientIP())
	}
}

// setupLogging ghi log ra stdout (journald) và thêm file LOG_FILE nếu có
// (Promtail đọc file này để đẩy vào Loki).
func setupLogging() {
	lf := os.Getenv("LOG_FILE")
	if lf == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(lf), 0o750); err != nil {
		log.Printf("không tạo được thư mục log %s: %v", filepath.Dir(lf), err)
		return
	}
	f, err := os.OpenFile(lf, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o640)
	if err != nil {
		log.Printf("không mở được LOG_FILE %s: %v", lf, err)
		return
	}
	log.SetOutput(io.MultiWriter(os.Stdout, f))
}

func main() {
	_ = godotenv.Load() // local: đọc backend/.env; production: EnvironmentFile của systemd
	setupLogging()

	addr := envOr("BIND_ADDR", "127.0.0.1:8081")
	dsn := mustEnv("DATABASE_URL")

	if mode := os.Getenv("GIN_MODE"); mode != "" {
		gin.SetMode(mode)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	if err := InitDB(ctx, dsn); err != nil {
		cancel()
		log.Fatalf("khởi động thất bại: %v", err)
	}
	cancel()
	log.Printf("đã kết nối PostgreSQL, sẵn sàng phục vụ")

	srv := &http.Server{
		Addr:              addr,
		Handler:           newRouter(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("notes-api lắng nghe tại %s", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("lỗi HTTP server: %v", err)
		}
	}()

	// Tắt mềm khi systemd gửi SIGTERM (systemctl restart / stop).
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Printf("nhận tín hiệu tắt, đang đóng kết nối...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("lỗi khi shutdown: %v", err)
	}
	if pool != nil {
		pool.Close()
	}
	log.Printf("đã dừng sạch")
}
