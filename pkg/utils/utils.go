package utils

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
)

func ParseBody(r *http.Request, x any) {
	body, err := io.ReadAll(r.Body)
	if err!= nil {
		log.Fatal(err)
	}
	err = json.Unmarshal([]byte(body), x)
	if err != nil {
		return
	}
}

func WriteJSON(w http.ResponseWriter, status int, data any){
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	err := json.NewEncoder(w).Encode(data)
	if err != nil {
		log.Printf("error while writing JSON response: %s", err)
	}
}
