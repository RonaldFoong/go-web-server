package main

import (
	"fmt"
	"log"
	"net/http"
	"sync/atomic"
	"io"
	"encoding/json"
	"strings"
)

type apiConfig struct {
	fileserverHits atomic.Int32
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Add(1)
		next.ServeHTTP(w, r)
	})
}

func (cfg *apiConfig) middlewareMetricsReset(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cfg.fileserverHits.Store(0)
		next.ServeHTTP(w, r)
	})
}

func main() {
	mux := http.NewServeMux()
	const port = "8080"
	server := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	apiCfg := apiConfig{}
	mux.Handle("/app/", apiCfg.middlewareMetricsInc(http.StripPrefix("/app/", http.FileServer(http.Dir(".")))))
	mux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, request *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(200)
		w.Write([]byte("OK\n"))
	})
	mux.HandleFunc("GET /admin/metrics", func(w http.ResponseWriter, request *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(200)
		w.Write([]byte(fmt.Sprintf(`
			<html>
			<body>
				<h1>Welcome, Chirpy Admin</h1>
				<p>Chirpy has been visited %d times!</p>
			</body>
			</html>`, apiCfg.fileserverHits.Load())))
	})
	mux.Handle("POST /admin/reset", apiCfg.middlewareMetricsReset(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	})))
	mux.HandleFunc("POST /api/validate_chirp", func(w http.ResponseWriter, r *http.Request) {
		type param struct {
			Body string `json:"body"`
		}

		data, err := io.ReadAll(r.Body)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(400)
			w.Write([]byte(fmt.Sprintf(`{"error":"Error reading request: %v"}`, err)))
			return
		}
		reqBody := param{}
		err = json.Unmarshal(data, &reqBody)
		if err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(400)
			w.Write([]byte(fmt.Sprintf(`{"error":"Error unmarshalling request: %v"}`, err)))
			return
		}

		if len(reqBody.Body) > 140 {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(400)
			w.Write([]byte(`{"error":"Chirp is too long"}`))
			return
		}

		badWords := map[string]struct{}{
			"kerfuffle": {},
			"sharbert": {}, 
			"fornax": {},
		}
		words := strings.Fields(reqBody.Body)
		for i := 0; i < len(words); i++ {
			if _, exists := badWords[strings.ToLower(words[i])]; exists {
				words[i] = "****"
			}
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		w.Write([]byte(fmt.Sprintf(`{"cleaned_body":"%s"}`, strings.Join(words, " "))))
	})

	log.Printf("Serving files from %s on port: %s\n", ".", port)
	log.Fatal(server.ListenAndServe())
}
