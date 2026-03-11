package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	// logger - запись и хранение информации о событиях
	logger := log.New(os.Stdout, "server", log.LstdFlags|log.Lshortfile)
	// serverSample - экземпляр сервера с настроенными параметрами и хендлерами
	serverSample := server.CreateServer(logger)
	// запуск сервера методом ListenAndServe
	err := serverSample.Server.ListenAndServe()
	if err != nil {
		// обработка ошибки с уровнем Fatal
		logger.Fatal("Ошибка при запуске сервера: ", err)
	}

}
