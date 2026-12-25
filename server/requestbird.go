package server

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
)

var requestBirdFile = "requested_bird.txt"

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

	err := os.WriteFile(requestBirdFile, []byte(request.RequestedBird), 0644)
	if err != nil {
		http.Error(w, "Failed to write file "+err.Error(), 400)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)

	json.NewEncoder(w).Encode(BirdRequestResponse{Result: "success"})
}

type RequestedBirdResponse struct {
	RequestedBird string `json:"requested_bird"`
}

func getRequestedBird(w http.ResponseWriter, req *http.Request) {
	contents, err := os.ReadFile(requestBirdFile)
	if err != nil || strings.TrimSpace(string(contents)) == "" {
		http.Error(w, "Failed to read file contents", 400)
		return
	}

	err = os.Truncate(requestBirdFile, 0)
	if err != nil {
		http.Error(w, "Failed to truncate file", 400)
		return
	}

	strContents := strings.TrimSpace(string(contents))
	response := RequestedBirdResponse{RequestedBird: strContents}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)

	json.NewEncoder(w).Encode(response)

}
