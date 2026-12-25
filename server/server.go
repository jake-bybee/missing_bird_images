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
var imagesFolder = "newImages"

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
	router.HandleFunc("POST /uploadImage", addNewImage)
	router.HandleFunc("GET /getImages", getImages)

	fmt.Println("Listening on port 9000")
	http.ListenAndServe("0.0.0.0:9000", router)

}

type AddNewImage struct {
	FileName string `json:"file_name"`
	File     []byte `json:"file"`
}

type SendImage struct {
	FileName string `json:"file_name"`
	File     []byte `json:"file"`
}

func getImages(w http.ResponseWriter, req *http.Request) {
	files, err := os.ReadDir(imagesFolder)
	if err != nil {
		http.Error(w, "Failed to read files", 400)
		return
	}
	retArr := []SendImage{}
	for _, v := range files {
		retArr = append(retArr, createSendStruct(v))
	}

	payload, err := json.Marshal(retArr)
	if err != nil {
		http.Error(w, "Failed to marshal data", 400)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_, err = w.Write(payload)
	if err != nil {
		http.Error(w, "Failed to write response", 400)
		return
	}

	clearImageFolder()

}

func clearImageFolder() {
	files, err := os.ReadDir(imagesFolder)
	if err != nil {
		fmt.Println("Failed to read files", err)
		return
	}
	for _, v := range files {
		err := os.Remove(imagesFolder + "/" + v.Name())
		if err != nil {
			fmt.Println("Failed to remove file", v.Name(), err)
		}
	}
}

func createSendStruct(file os.DirEntry) SendImage {
	res := SendImage{}
	data, err := os.ReadFile(imagesFolder + "/" + file.Name())
	if err != nil {
		return SendImage{}
	}
	res.File = data
	res.FileName = file.Name()

	return res
}

func addNewImage(w http.ResponseWriter, req *http.Request) {
	bodyBytes, err := io.ReadAll(req.Body)
	if err != nil {
		http.Error(w, "Invalid request", 400)
		return
	}
	var reqBody AddNewImage
	err = json.Unmarshal(bodyBytes, &reqBody)
	if err != nil || len(reqBody.FileName) <= 0 || len(reqBody.File) <= 0 {
		http.Error(w, "Bad request", 400)
		return
	}
	if err := os.MkdirAll(imagesFolder, 0755); err != nil {
		http.Error(w, "Failed to create directory", 500)
		return
	}

	fileName := imagesFolder + "/" + reqBody.FileName
	err = os.WriteFile(fileName, reqBody.File, 0644)
	if err != nil {
		os.Remove(fileName)
		http.Error(w, "Failed to write file", 400)
		return
	}

	w.WriteHeader(200)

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
