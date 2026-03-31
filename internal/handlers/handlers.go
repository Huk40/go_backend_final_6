package handlers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.Error(w, "page not found", http.StatusNotFound)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	http.ServeFile(w, r, "index.html")
}
func UploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/upload" {
		http.Error(w, "page not found", http.StatusNotFound)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "failed to get file from form", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "failed to read uploaded file", http.StatusInternalServerError)
		return
	}

	input := string(data)
	result, err := service.Convert(input)
	if err != nil {
		http.Error(w, "failed to convert data", http.StatusInternalServerError)
		return
	}

	ext := filepath.Ext(header.Filename)
	timeStr := time.Now().UTC().Format("20060102_150405")
	fileName := timeStr + ext

	outFile, err := os.Create(fileName)
	if err != nil {
		http.Error(w, "failed to create local file", http.StatusInternalServerError)
		return
	}
	defer outFile.Close()

	if _, err := outFile.Write([]byte(result)); err != nil {
		http.Error(w, "failed to write result to file", http.StatusInternalServerError)
		return
	}

	if _, err := w.Write([]byte(result)); err != nil {
		http.Error(w, "failed to send response", http.StatusInternalServerError)
		return
	}
}
