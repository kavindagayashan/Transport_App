package middleware

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
)

// Transforms form-data and x-www-form-urlencoded to JSON
func NormalizeRequestBody(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		contentType := r.Header.Get("Content-Type")

		// Normalize x-www-form-urlencoded
		if strings.HasPrefix(contentType, "application/x-www-form-urlencoded") {
			if err := r.ParseForm(); err != nil {
				http.Error(w, "Invalid form input", http.StatusBadRequest)
				return
			}
			formJSON := formToJSON(r.PostForm)
			r.Body = io.NopCloser(strings.NewReader(formJSON))
			r.Header.Set("Content-Type", "application/json") 
		}

		// Normalize multipart/form-data
		if strings.HasPrefix(contentType, "multipart/form-data") {
			if err := r.ParseMultipartForm(32 << 20); err != nil { // 32MB max memory
				http.Error(w, "Invalid multipart input", http.StatusBadRequest)
				return
			}
			formJSON := formToJSON(r.MultipartForm.Value)
			r.Body = io.NopCloser(strings.NewReader(formJSON))
			r.Header.Set("Content-Type", "application/json") 
		}

		next.ServeHTTP(w, r)
	})
}

// Converts form values to JSON string
func formToJSON(form map[string][]string) string {
	m := make(map[string]string)
	for key, values := range form {
		if len(values) > 0 {
			m[key] = values[0]
		}
	}
	jsonBytes, _ := json.Marshal(m)
	return string(jsonBytes)
}
