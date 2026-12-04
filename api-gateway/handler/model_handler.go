package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"time"
)

var flaskServiceURL string

func init() {

	flaskServiceURL = os.Getenv("FLASK_SERVICE_URL")
	if flaskServiceURL == "" {
		flaskServiceURL = "http://backend_flask:5000/verify"
		log.Printf("Peringatan: FLASK_SERVICE_URL tidak diset, menggunakan default: %s\n", flaskServiceURL)
	}
}

type FlaskFaceVerificationResponse struct {
	IsHuman    bool    `json:"is_human"`
	Confidence float64 `json:"confidence"`
	Error      string  `json:"error,omitempty"`
}

func VerifyFaceHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {

		http.Error(w, "Metode tidak diizinkan", http.StatusMethodNotAllowed)
		return
	}

	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		log.Printf("Error parsing multipart form: %v\n", err)
		http.Error(w, "Gagal parse form data", http.StatusBadRequest)
		return
	}

	file, handler, err := r.FormFile("image")
	if err != nil {
		log.Printf("Error mendapatkan file 'image': %v\n", err)
		http.Error(w, "File 'image' tidak ditemukan atau bermasalah", http.StatusBadRequest)
		return
	}
	defer file.Close()

	var requestBodyToFlask bytes.Buffer
	mpWriter := multipart.NewWriter(&requestBodyToFlask)

	flaskFileField, err := mpWriter.CreateFormFile("image_file", handler.Filename)
	if err != nil {
		log.Printf("Error membuat form file untuk Flask: %v\n", err)
		http.Error(w, "Kesalahan internal server (form create)", http.StatusInternalServerError)
		return
	}
	if _, err := io.Copy(flaskFileField, file); err != nil {
		log.Printf("Error menyalin file ke form Flask: %v\n", err)
		http.Error(w, "Kesalahan internal server (file copy)", http.StatusInternalServerError)
		return
	}
	mpWriter.Close()

	flaskReq, err := http.NewRequest("POST", flaskServiceURL, &requestBodyToFlask)
	if err != nil {
		log.Printf("Error membuat request ke Flask: %v\n", err)
		http.Error(w, "Kesalahan internal server (req create)", http.StatusInternalServerError)
		return
	}
	flaskReq.Header.Set("Content-Type", mpWriter.FormDataContentType())

	client := &http.Client{Timeout: 45 * time.Second}
	flaskResp, err := client.Do(flaskReq)
	if err != nil {
		log.Printf("Error mengirim request ke Flask service di %s: %v\n", flaskServiceURL, err)
		http.Error(w, "Gagal menghubungi layanan verifikasi wajah", http.StatusServiceUnavailable)
		return
	}
	defer flaskResp.Body.Close()

	var flaskAPIResponse FlaskFaceVerificationResponse

	if err := json.NewDecoder(flaskResp.Body).Decode(&flaskAPIResponse); err != nil {

		bodyBytes, _ := io.ReadAll(flaskResp.Body)
		log.Printf("Error decode JSON dari Flask (status: %d): %v. Body mentah: %s\n", flaskResp.StatusCode, err, string(bodyBytes))
		http.Error(w, "Format respons tidak valid dari layanan verifikasi wajah", http.StatusInternalServerError)
		return
	}

	if flaskResp.StatusCode != http.StatusOK {
		log.Printf("Layanan Flask merespons dengan error (status %d): %s\n", flaskResp.StatusCode, flaskAPIResponse.Error)

		http.Error(w, fmt.Sprintf("Layanan verifikasi wajah error: %s", flaskAPIResponse.Error), flaskResp.StatusCode)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(flaskAPIResponse)
}
