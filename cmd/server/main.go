package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"campus-lost-found/internal/config"
	"campus-lost-found/internal/httpapi"
	"campus-lost-found/internal/service"
	"campus-lost-found/internal/store"
	"campus-lost-found/internal/worker"
)

func main() {
	cfg := config.Load()

	if err := ensureDir(cfg.DBPath); err != nil {
		log.Fatalf("ensure db dir: %v", err)
	}

	db, err := store.New(cfg.DBPath)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer db.Close()

	svc := service.New(db)
	service.SetUploadDir(cfg.UploadDir)
	api := httpapi.New(svc)
	handler := api.Router()

	if cfg.StaticDir != "" {
		handler = wrapStatic(handler, cfg.StaticDir)
	}

	expiry := worker.NewExpiry(svc, cfg.ExpiryAfter, cfg.WorkerInterval)
	expiry.Start()
	defer expiry.Stop()

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: handler,
	}

	go func() {
		log.Printf("listening on :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("shutdown: %v", err)
	}
	log.Println("server stopped")
}

func wrapStatic(next http.Handler, dir string) http.Handler {
	fs := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.ServeFile(w, r, dir+"/index.html")
			return
		}
		if isAPIPath(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		fs.ServeHTTP(w, r)
	})
}

func isAPIPath(p string) bool {
	return len(p) >= 5 && p[:5] == "/api/" || p == "/healthz"
}

func ensureDir(path string) error {
	dir := "."
	for i := 0; i < len(path); i++ {
		if path[i] == '/' {
			dir = path[:i]
		}
	}
	if dir == "." || dir == path {
		return nil
	}
	return os.MkdirAll(dir, 0o755)
}
