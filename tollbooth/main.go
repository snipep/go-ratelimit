package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	tollbooth "github.com/didip/tollbooth/v7"
)

type Message struct {
	Status string `json:"status"`
	Body   string `json:"body"`
}

func endpointHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	message := Message{
		Status: "Successful",
		Body:   "Hi!, You've reached the API. How may I help you?",
	}
	err := json.NewEncoder(w).Encode(&message)
	if err != nil {
		return
	}
}

func main() {
	message := Message{
		Status: "Request Failed",
		Body:   "The API is at capacity, try again later",
	}
	jsonMessage, _ := json.Marshal(message)
	tbthLimiter := tollbooth.NewLimiter(2, nil)
	tbthLimiter.SetMessageContentType("application/json")
	tbthLimiter.SetMessage(string(jsonMessage))
	http.Handle("/ping", tollbooth.LimitFuncHandler(tbthLimiter, endpointHandler))
	server := &http.Server{
		Addr:              ":8000",
		Handler:           http.DefaultServeMux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	err := server.ListenAndServe()
	if err != nil {
		log.Print("There was an error listening on port :8000", err)
	}
}
