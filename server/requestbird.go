package server

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
)

type BirdRequestInput struct {
	RequestedBird string `json:"requested_bird"`
}

type BirdRequestResponse struct {
	Result string `json:"response"`
}

func requestBirdHandler(w http.ResponseWriter, req *http.Request) {
	requestBody := io.Reader(req.Body)
	var request BirdRequestInput
	json.NewDecoder(requestBody).Decode(&request)

	err := os.WriteFile("requested_bird.txt", []byte(request.RequestedBird), 0644)
	if err != nil {
		http.Error(w, "Failed to write file "+err.Error(), 400)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)

	json.NewEncoder(w).Encode(BirdRequestResponse{Result: "success"})
}
