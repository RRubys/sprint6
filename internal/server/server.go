package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

// Чтобы не происходило копирования логгера при передаче из main в CreateServer
// и при создании serverInstance в CreateServer, в структуре Server и во входной сигнатуре CreateServer
// используется указатель *log.Logger вместо значения log.Logger, указанного в техзадании

// Структура сервера
type Server struct {
	Logger     *log.Logger
	HTTPServer http.Server
}

// Функция, создающая сервер
func CreateServer(loggerPointer *log.Logger) *Server {
	router := http.NewServeMux()

	router.HandleFunc("/", handlers.RootHandler)
	router.HandleFunc("/upload", handlers.UploadHandler)

	serverInstance := Server{
		Logger: loggerPointer,
		HTTPServer: http.Server{
			Addr:         ":8080",
			Handler:      router,
			ErrorLog:     loggerPointer,
			ReadTimeout:  5 * time.Second,
			WriteTimeout: 10 * time.Second,
			IdleTimeout:  15 * time.Second,
		},
	}

	return &serverInstance
}
