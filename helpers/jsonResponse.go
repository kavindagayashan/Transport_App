package helpers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// Capitalize the first letter of a string
func capitalize(msg string) string {
	if len(msg) == 0 {
		return msg
	}
	return strings.ToUpper(msg[:1]) + msg[1:]
}

func SendJSON(w http.ResponseWriter, status int, message string, err error, rawData ...map[string]interface{}) {
	// Create a struct-like map to preserve key order
	type OrderedResponse struct {
		Status  int                    `json:"status"`
		Message string                 `json:"message"`
		Data    map[string]interface{} `json:"-"`
	}

	resp := OrderedResponse{
		Status:  status,
		Message: capitalize(message),
	}

	// Encode manually to preserve order
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	encoder := json.NewEncoder(w)
	w.Write([]byte(`{`)) // start object

	// Write status and message first
	w.Write([]byte(`"status":` + fmt.Sprint(resp.Status) + `,`))
	w.Write([]byte(`"message":` + strconv.Quote(resp.Message)))

	// Merge any rawData fields
	if len(rawData) > 0 {
		for k, v := range rawData[0] {
			w.Write([]byte(`,` + strconv.Quote(k) + `:`))
			encoder.Encode(v) // will automatically serialize value
			// remove trailing newline from Encode
			w.Write([]byte(strings.TrimSuffix("\n", "")))
		}
	}

	w.Write([]byte(`}`)) // end object

	// Log if error
	// if err != nil && status >= 400 {
	// 	Log.WithFields(logrus.Fields{
	// 		"status":  status,
	// 		"message": message,
	// 		"error":   err.Error(),
	// 	}).Error("Request failed")
	// }
}

// 200 OK
func SendOK(w http.ResponseWriter, message string, data interface{}) {
	var rawData map[string]interface{}

	if m, ok := data.(map[string]interface{}); ok {
		rawData = m
	} else {
		// Wrap non-map types into a "data" key
		rawData = map[string]interface{}{
			"data": data,
		}
	}

	SendJSON(w, http.StatusOK, message, nil, rawData)
}

// 201 Created
func SendCreated(w http.ResponseWriter, message string, data interface{}) {
	var rawData map[string]interface{}

	if m, ok := data.(map[string]interface{}); ok {
		rawData = m
	} else {
		rawData = map[string]interface{}{
			"data": data,
		}
	}

	SendJSON(w, http.StatusCreated, message, nil, rawData)
}

// 204 No Content (no body response)
func SendNoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

// 400 Bad Request
func SendBadRequest(w http.ResponseWriter, message string, err error) {
	SendJSON(w, http.StatusBadRequest, message, err)
}

// 401 Unauthorized
func SendUnauthorized(w http.ResponseWriter, message string, err error) {
	SendJSON(w, http.StatusUnauthorized, message, err)
}

// 403 Forbidden
func SendForbidden(w http.ResponseWriter, message string, err error) {
	SendJSON(w, http.StatusForbidden, message, err)
}

// 404 Not Found
func SendNotFound(w http.ResponseWriter, message string, err error) {
	SendJSON(w, http.StatusNotFound, message, err)
}

// 409 Conflict
func SendConflict(w http.ResponseWriter, message string, err error) {
	SendJSON(w, http.StatusConflict, message, err)
}

// 500 Internal Server Error
func SendInternalError(w http.ResponseWriter, message string, err error) {
	SendJSON(w, http.StatusInternalServerError, message, err)
}
