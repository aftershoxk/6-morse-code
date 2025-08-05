package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func HandleRoot(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "недопустимый метод", http.StatusMethodNotAllowed)
		return
	}
	i, err := os.ReadFile("index.html")
	if err != nil {
		http.Error(w, "ошибка чтения файла", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html")
	w.Write(i)
}

func HandleUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "недопустимый метод", http.StatusMethodNotAllowed)
		return
	}
	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		http.Error(w, "ошибка парсинга", http.StatusInternalServerError)
		return
	}
	myFile, myFileHeader, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "ошибка получения файла", http.StatusInternalServerError)
		return
	}
	defer myFile.Close()
	byteFile, err := io.ReadAll(myFile)
	if err != nil {
		http.Error(w, "ошибка чтения файла", http.StatusInternalServerError)
		return
	}
	convertedFile, err := service.Convert(string(byteFile))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	t := time.Now().UTC().String()
	ext := filepath.Ext(myFileHeader.Filename)
	filename := fmt.Sprintf("%s%s", strings.ReplaceAll(t, ":", "-"), ext)
	newFile, err := os.Create(filename)
	if err != nil {
		http.Error(w, "ошибка создания файла", http.StatusInternalServerError)
		return
	}
	defer newFile.Close()
	_, err = newFile.WriteString(convertedFile)
	if err != nil {
		http.Error(w, "ошибка создания файла", http.StatusInternalServerError)
		return
	}
	if _, err := w.Write([]byte(convertedFile)); err != nil {
		http.Error(w, "ошибка отправки ответа", http.StatusInternalServerError)
	}
}
