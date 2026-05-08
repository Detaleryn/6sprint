package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// MainHandle возвращает HTML страницу с формой загрузки файла
func MainHandle(res http.ResponseWriter, req *http.Request) {
	http.ServeFile(res, req, "./index.html")
}

// UploadHandler обрабатывает загрузку файла,
// выполяет конвертацию текста и сохраняет результат
// в созданный локальный файл
func UploadHandler(res http.ResponseWriter, req *http.Request) {
	var data []byte
	var convertString string
	file, handler, err := req.FormFile("myFile")
	if err != nil {
		http.Error(res, "ошибка при получении файла", http.StatusInternalServerError)
		return
	}
	defer file.Close()
	data, err = io.ReadAll(file)
	if err != nil {
		return
	}
	convertString, err = service.MorseOrRussian(string(data))
	if err != nil {
		http.Error(res, "ошибка конвертации", http.StatusInternalServerError)
		return
	}
	fileName := time.Now().UTC().Format("2006-01-02-15-04-05")
	fileExt := filepath.Ext(handler.Filename)
	newFile, err := os.Create(fileName + fileExt)
	if err != nil {
		http.Error(res, "ошибка при создании файла", http.StatusInternalServerError)
		return
	}
	defer newFile.Close()
	_, err = fmt.Fprint(newFile, convertString)
	if err != nil {
		http.Error(res, "ошибка чтения файла", http.StatusInternalServerError)
		return
	}
	fmt.Fprint(res, convertString)
}
