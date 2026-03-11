package handlers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// handlerOne - чтения из файла и возврат HTML
func HandlerOne(res http.ResponseWriter, req *http.Request) {
	contents, err := os.ReadFile("index.html")
	if err != nil {
		// http.Error - вывод ошибки в тело ответа не используя запись через метод Write()
		http.Error(res, "Ошибка чтения файла", http.StatusInternalServerError)
		return
	}
	// Метод Wtire() - запись HTML в тело ответа
	res.Write(contents)
}

// HandleTwo - Получение файла из формы и
func HandlerTwo(res http.ResponseWriter, req *http.Request) {
	// ParseMultipartForm - разбор данных формы
	err := req.ParseMultipartForm(0)
	if err != nil {
		// http.Error - вывод ошибки в тело ответа не используя запись через метод Write()
		http.Error(res, "Ошибка парсинга файла", http.StatusInternalServerError)
		return
	}
	// Возвращаем первый загруженный файл загруженный с указанным ключом
	file, fileHeader, err := req.FormFile("myFile")
	if err != nil {
		// http.Error - вывод ошибки в тело ответа не используя запись через метод Write()
		http.Error(res, "Ошибка получения файла", http.StatusInternalServerError)
		return
	}
	// Метод Close - обязательное закрытие файла
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		// http.Error - вывод ошибки в тело ответа не используя запись через метод Write()
		http.Error(res, "Ошибка чтения файла", http.StatusInternalServerError)

		return
	}
	// service.Convert - Вызов функции автоматического конвертирования данных
	convertString, err := service.Convert(string(data))
	if err != nil {
		// http.Error - вывод ошибки в тело ответа не используя запись через метод Write()
		http.Error(res, "Ошибка конвертации строки", http.StatusInternalServerError)
		return
	}
	// Задаем название нового файла
	NameFile := time.Now().UTC().String() + filepath.Ext(fileHeader.Filename)
	//NameFile := time.Now().UTC().Format("2006-01-02") + filepath.Ext(fileHeader.Filename)
	// Создание файла и запись данных. Закрытие файла происходит автоматически
	err = os.WriteFile(NameFile, []byte(convertString), 0755)
	if err != nil {
		//http.Error(res, "Ошибка записи данных в файл", http.StatusInternalServerError)
		return
	}
	// Метод Wtire() - запись строки в тело ответа
	res.Write([]byte(convertString))
}
