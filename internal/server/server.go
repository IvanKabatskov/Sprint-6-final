package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

// Config - структура для создания сервера
type ConfigServer struct {
	Server http.Server
	Loger  *log.Logger
}

// createServer - функция для создания сервера
func CreateServer(loger *log.Logger) *ConfigServer {
	// newRouter - переменная, содержит маршрутизатор
	router := http.NewServeMux()
	// Регистрация первого хендлера
	router.HandleFunc("/", handlers.HandlerOne)
	// Регистрация второго хендлера
	router.HandleFunc("/upload", handlers.HandlerTwo)
	// server - экземпляр структуры сервиса - ConfigServer
	config := &ConfigServer{
		Server: http.Server{
			Addr:         ":8080",
			Handler:      router,
			ErrorLog:     loger,
			ReadTimeout:  5 * time.Second,
			WriteTimeout: 10 * time.Second,
			IdleTimeout:  15 * time.Second,
		},
		Loger: loger,
	}
	return config
}
