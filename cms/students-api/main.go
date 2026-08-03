package main

// to start the server "go run cms/students-api/main.go -config config/local.yaml"
//run this from the root directory of the project
import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/atulpatilcoding/Students_API/internal/config"
	"github.com/atulpatilcoding/Students_API/internal/http/handlers/student"
	"github.com/atulpatilcoding/Students_API/internal/storage/sqlite"
)

func main() {
	//Load config

	//fmt.Println("the main file is runnning")

	cfg := config.MustLoad()

	//Database setup

	storage, err := sqlite.New(cfg)
	if err != nil {
		log.Fatal(err)
	}

	slog.Info("Storage Initialized", slog.String("env", cfg.Env), slog.String("version", "1.1.1"))
	//Setup router

	router := http.NewServeMux()

	router.HandleFunc("POST /api/students", student.New(storage))
	router.HandleFunc("GET /api/student/{id}", student.GetById(storage))
	router.HandleFunc("GET /api/students", student.GetList(storage))

	//Setup server

	server := http.Server{
		Addr:    cfg.Addr,
		Handler: router,
	}

	slog.Info("Server Started on:\n", slog.String("Address", cfg.Addr))

	done := make(chan os.Signal, 1)

	signal.Notify(done, os.Interrupt, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		err := server.ListenAndServe()
		if err != nil {
			log.Fatalf("failed to start server: %v", err)
		}
	}()

	<-done

	slog.Info("shutting down the server ")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = server.Shutdown(ctx)
	if err != nil {
		slog.Error("failed to shutdown server:", slog.String("error", err.Error()))
	}

	slog.Info("Server Shut Down Successfully")
}
