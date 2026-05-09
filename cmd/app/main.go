package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
	core_config "github.com/thgonex/tournament-tracker/internal/core/config"
	core_logger "github.com/thgonex/tournament-tracker/internal/core/logger"
	core_http_middleware "github.com/thgonex/tournament-tracker/internal/core/transport/http/middleware"
	repository_postgres "github.com/thgonex/tournament-tracker/internal/features/tournaments/repository/postgres"
	tournaments_service "github.com/thgonex/tournament-tracker/internal/features/tournaments/service"
	tournaments_http_transport "github.com/thgonex/tournament-tracker/internal/features/tournaments/transport/http"
	"go.uber.org/zap"
)

func main() {
	config, err := core_config.NewConfig()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	loggerParams := core_logger.Config{
		Level: config.Logger.Level,
		Folder: config.Logger.Folder,
	}

	l, err := core_logger.NewLogger(loggerParams)
	if err != nil {
		log.Fatalf("init logger: %v", err)
	}
	defer l.Close()

	connString := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s timezone=%s",
		config.DB.Host,
		config.DB.Port,
		config.DB.User,
		config.DB.Password,
		config.DB.Name,
		config.DB.SSLMode,
		config.DB.Timezone,
	)

	db, err := sql.Open("postgres", connString)
	if err != nil {
		l.Fatal("failed to open db", zap.Error(err))
	}

	if err := db.Ping(); err != nil {
		l.Fatal("db ping error", zap.Error(err))
	}

	tourRepo := repository_postgres.NewRepository(db)
	tourService := tournaments_service.NewTourService(tourRepo)
	tourHandler := tournaments_http_transport.NewTourHTTPHandler(tourService, l)

	mux := mux.NewRouter()
	mux.HandleFunc("/tournaments", tourHandler.GetTours).Methods("GET")
	mux.HandleFunc("/tournaments", tourHandler.CreateTour).Methods("POST")
	mux.HandleFunc("/tournaments/{id}", tourHandler.DeleteTour).Methods("DELETE")
	mux.HandleFunc("/tournaments/{id}", tourHandler.UpdateTour).Methods("PATCH")

	mw := core_http_middleware.NewMiddleware(l)

	var handler http.Handler = mux
	handler = mw.Logging(handler)
	handler = mw.RequestID(handler)
	handler = mw.Recovery(handler)

	l.Debug("server started on :8080")
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	go func() {
		if err := http.ListenAndServe(":8080", handler); err != nil && err != http.ErrServerClosed {
			log.Fatalf("failed to start server: %v", err)
		}
	}()

	<-quit
	l.Info("Server is shutting down...")
}
