package main

import (
	cryptoRand "crypto/rand"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
)

type Storage struct {
	mu       sync.RWMutex
	keyToURL map[string]string
	urlToKey map[string]string
}

func NewStorage() *Storage {
	return &Storage{
		keyToURL: make(map[string]string),
		urlToKey: make(map[string]string),
	}
}

func (s *Storage) GetByKey(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	url, ok := s.keyToURL[key]

	return url, ok
}

func (s *Storage) GetOrCreateKey(url string, gen func() (string, error)) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if k, ok := s.urlToKey[url]; ok {
		return k, nil
	}

	for {
		key, err := gen()
		if err != nil {
			return "", err
		}

		if _, exists := s.keyToURL[key]; !exists {
			s.keyToURL[key] = url
			s.urlToKey[url] = key

			return key, nil
		}
	}
}

type shortenRequest struct {
	URL string `json:"url"`
}

type shortenResponse struct {
	URL string `json:"url"`
	Key string `json:"key"`
}

func generateKey(nBytes int) (string, error) {
	buf := make([]byte, nBytes)

	_, err := cryptoRand.Read(buf)
	if err != nil {
		return "", err
	}

	return hex.EncodeToString(buf), nil
}

func shortenHandler(store *Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		defer r.Body.Close()

		var req shortenRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.URL == "" {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}

		key, err := store.GetOrCreateKey(req.URL, func() (string, error) {
			return generateKey(5)
		})
		if err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		resp := shortenResponse{
			URL: req.URL,
			Key: key,
		}

		w.Header().Set("Content-Type", "application/json")

		if err := json.NewEncoder(w).Encode(&resp); err != nil {
			log.Println("encode error:", err)
		}
	}
}

func redirectHandler(store *Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		path := r.URL.Path
		if !strings.HasPrefix(path, "/go/") {
			http.NotFound(w, r)
			return
		}

		key := strings.TrimPrefix(path, "/go/")
		if key == "" {
			http.Error(w, "key not found", http.StatusNotFound)
			return
		}

		url, ok := store.GetByKey(key)
		if !ok {
			http.Error(w, "key not found", http.StatusNotFound)
			return
		}

		http.Redirect(w, r, url, http.StatusFound)
	}
}

func main() {
	port := flag.Int("port", 8080, "port to listen on")
	flag.Parse()

	addr := fmt.Sprintf(":%d", *port)

	store := NewStorage()

	mux := http.NewServeMux()
	mux.Handle("/shorten", shortenHandler(store))
	mux.Handle("/go/", redirectHandler(store))

	log.Printf("listening on %s\n", addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
