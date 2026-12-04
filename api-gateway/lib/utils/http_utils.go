package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
)

func HandleRequestBody(w http.ResponseWriter, r *http.Request, target interface{}) bool {
	if r.Body == nil {
		SendErrorResponse(w, http.StatusBadRequest, "Request body tidak boleh kosong.")
		return false
	}
	defer r.Body.Close()

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("ERROR: HandleRequestBody - Reading request body: %v", err)
		SendErrorResponse(w, http.StatusInternalServerError, "Gagal membaca request body.")
		return false
	}

	if len(bodyBytes) == 0 {
		log.Println("ERROR: HandleRequestBody - Request body is empty after reading")
		SendErrorResponse(w, http.StatusBadRequest, "Request body tidak boleh kosong.")
		return false
	}

	err = json.Unmarshal(bodyBytes, target)
	if err != nil {
		log.Printf("ERROR: HandleRequestBody - Unmarshalling request body: %v. Body: %s", err, string(bodyBytes))
		SendErrorResponse(w, http.StatusBadRequest, fmt.Sprintf("Format JSON request tidak valid: %v", err))
		return false
	}
	return true
}

func writeJSONResponse(w http.ResponseWriter, statusCode int, payload interface{}) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)

	jsonBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	_, err = w.Write(jsonBytes)
	return err
}

func SendSuccessResponse(w http.ResponseWriter, httpStatusCode int, data interface{}) {
	payload := map[string]interface{}{
		"status": "success",
	}
	if data != nil {
		payload["data"] = data
	}

	if err := writeJSONResponse(w, httpStatusCode, payload); err != nil {
		log.Printf("ERROR [Utils]: Failed to send success response: %v. Payload: %+v", err, payload)
		http.Error(w, `{"status":"error","error":"Internal Server Error during success response"}`, http.StatusInternalServerError)

	}
}

func SendErrorResponse(w http.ResponseWriter, httpStatusCode int, errorMessage string) {
	if errorMessage == "" {
		errorMessage = http.StatusText(httpStatusCode)
	}

	payload := map[string]interface{}{
		"status": "error",
		"error":  errorMessage,
	}

	err := writeJSONResponse(w, httpStatusCode, payload)
	if err != nil {
		log.Printf("ERROR [Utils]: Failed to send error response: %v. Payload: %+v", err, payload)
		http.Error(w, `{"status":"error","error":"Internal Server Error during error response"}`, http.StatusInternalServerError)
	}
}

func GetPaginationParams(r *http.Request, defaultPage, defaultLimit, maxLimit int) (page, limit int) {

	page = defaultPage
	limit = defaultLimit

	pageStr := r.URL.Query().Get("page")
	if pageStr != "" {
		pageInt, err := strconv.ParseInt(pageStr, 10, 32)
		if err == nil && pageInt > 0 {
			page = int(pageInt)
		} else {
			log.Printf("WARN: Invalid 'page' query parameter '%s', using default %d", pageStr, defaultPage)
		}
	}

	limitStr := r.URL.Query().Get("limit")
	if limitStr != "" {
		limitInt, err := strconv.ParseInt(limitStr, 10, 32)
		if err == nil && limitInt > 0 {
			limit = int(limitInt)
		} else {
			log.Printf("WARN: Invalid 'limit' query parameter '%s', using default %d", limitStr, defaultLimit)
		}
	}

	if limit > maxLimit {
		log.Printf("WARN: Requested limit %d exceeds maximum %d, capping at max.", limit, maxLimit)
		limit = maxLimit
	}

	return page, limit
}
