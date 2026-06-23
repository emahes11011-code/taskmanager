package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/emahes11011-code/taskmanager/internal/db"
	"github.com/emahes11011-code/taskmanager/internal/handler"
	"github.com/emahes11011-code/taskmanager/internal/repository"
	"github.com/emahes11011-code/taskmanager/internal/service"
	"github.com/emahes11011-code/taskmanager/internal/worker"
)

func main() {
	// Contexto que se cancela cuando el programa recibe Ctrl+C
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	connStr := "postgres://admin:password@localhost:5432/taskmanager?sslmode=disable"
	pool, err := pgxpool.New(context.Background(), connStr)
	if err != nil {
		log.Fatal("Error al conectar a la base de datos:", err)
	}
	defer pool.Close()

	// Worker pool: buffer de 10 jobs, 3 workers en paralelo
	workerPool := worker.NewPool(10)
	workerPool.Start(ctx, 3)
	defer workerPool.Shutdown()

	// Inyección de dependencias
	queries := db.New(pool)
	taskRepo := repository.NewTaskRepository(queries)
	taskService := service.NewTaskService(taskRepo, workerPool)
	taskHandler := handler.NewTaskHandler(taskService)

	mux := http.NewServeMux()
	mux.Handle("/tasks", taskHandler)
	mux.Handle("/tasks/", taskHandler)

	/*
		log.Println("Servidor corriendo en http://localhost:8080")
		log.Fatal(http.ListenAndServe(":8080", mux))*/

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	// Lanza el servidor en una goroutine para no bloquear
	go func() {
		log.Println("Servidor corriendo en http://localhost:8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Error en el servidor:", err)
		}
	}()

	// Bloquea hasta recibir Ctrl+C
	<-ctx.Done() //para bloquear el main hasta que llegue la señal de apagado.
	log.Println("Apagando servidor...")
	server.Shutdown(context.Background())
}
