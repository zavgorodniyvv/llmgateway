package httpserver

import (
	"context"
	"encoding/json"
	"llmgateway/internal/llm"
	"llmgateway/internal/models"
	"log"
	"net/http"
)

type LLMClient interface {
	Ask(ctx context.Context, prompt string, systemPrompt string) (string, error)
	Translate(ctx context.Context, translateRequest models.TranslateRequest) (string, error)
}
type Server struct {
	port         string
	openAiClient LLMClient
}

func New(port string, llmClient *llm.OpenAIClient) *Server {
	return &Server{
		port:         port,
		openAiClient: llmClient,
	}
}

func Run(server *Server) {
	http.HandleFunc("/", server.rootPathHandler)
	http.HandleFunc("/translate", server.translatePathHandler)

	log.Print("Starting server on port ", server.port)
	http.ListenAndServe(":"+server.port, nil)
}

func (server *Server) translatePathHandler(w http.ResponseWriter, r *http.Request) {
	var request models.TranslateRequest
	err := json.NewDecoder(r.Body).Decode(&request)
	if err != nil {
		log.Print(err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	translate, err := server.openAiClient.Translate(r.Context(), request)
	if err != nil {
		log.Print(err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(translate))
}

func (server *Server) rootPathHandler(w http.ResponseWriter, r *http.Request) {
	city := r.URL.Query().Get("city")
	method := r.Method
	log.Print("Method is ", method)
	switch method {
	case "GET":
		server.GetHandler(w, city)
	case "POST":
		server.PostHandler(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (server *Server) GetHandler(w http.ResponseWriter, city string) (int, error) {
	write, err := w.Write([]byte("Go sends Hello to you from city of " + city))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
	return write, nil
}

func (server *Server) PostHandler(w http.ResponseWriter, r *http.Request) {
	var req models.TestRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		log.Print(err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	log.Print("Request: ", req)
	log.Print("Creating response")

	ask, err := server.openAiClient.Ask(r.Context(), req.RequestText, "")
	if err != nil {
		log.Printf("OpenAI request failed: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	var response = models.TestResponse{
		Text: ask,
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)

}
