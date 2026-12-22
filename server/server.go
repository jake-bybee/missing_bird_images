package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

var missingFile = "missing_birds.txt"

type MissingImagesRequest struct {
	MissingImage string `json:"missing_image"`
}

type MissingImagesResponse struct {
	Status bool `json:"status"`
}

func Start() {

	router := http.NewServeMux()
	router.HandleFunc("POST /", missingImages)
	router.HandleFunc("POST /requestBird", requestBirdHandler)
	router.HandleFunc("GET /requestBird", getRequestedBird)

	fmt.Println("Listening on port 9000")
	http.ListenAndServe("0.0.0.0:9000", router)

}

type AddNewImage struct {
	FileName string `json:"file_name"`
}

func addNewImage(w http.ResponseWriter, req *http.Request) {
	bodyBytes, err := io.ReadAll(req.Body)
	if err != nil {
		http.Error(w, "Invalid request", 400)
	}
	var reqBody AddNewImage
	json.Unmarshal(bodyBytes, &reqBody)

}

func missingImages(res http.ResponseWriter, req *http.Request) {

	var request MissingImagesRequest
	body, err := io.ReadAll(req.Body)
	if err != nil {
		http.Error(res, "Failed to read body "+err.Error(), 400)
		return
	}
	err = json.Unmarshal(body, &request)
	if err != nil {
		http.Error(res, "Invalid Payload", 400)
		return
	}
	fmt.Printf("Raw body: %q | Parsed: %q\n", string(body), request.MissingImage)

	if strings.TrimSpace(request.MissingImage) == "" {
		http.Error(res, "missing_image field is empty or missing", 400)
		return
	}

	if !isDuplicate(request.MissingImage) {
		file, err := os.OpenFile(missingFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			http.Error(res, "Failed to write new bird", 400)
			return
		}

		defer file.Close()

		_, err = file.Write([]byte(request.MissingImage + "\n"))
		if err != nil {
			http.Error(res, "Failed to write new bird", 400)
			return
		}
	}

	res.Header().Set("Content-Type", "application/json")
	res.WriteHeader(200)

	json.NewEncoder(res).Encode(MissingImagesResponse{Status: true})

}

func isDuplicate(missing string) bool {
	content, err := os.ReadFile(missingFile)
	if err != nil {
		return false
	}

	missingBirds := string(content)

	missingBirds = strings.TrimSpace(missingBirds)

	birds := strings.Split(missingBirds, "\n")

	for _, bird := range birds {
		if strings.TrimSpace(bird) == strings.TrimSpace(missing) {
			return true
		}
	}

	return false

}
