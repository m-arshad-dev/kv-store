package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/m-arshad-dev/kv-store/store"
)

func main() {

	s := store.NewStore()

	// POST /set
	http.HandleFunc("/set", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req struct {
			Key   string `json:"key"`
			Value string `json:"value"`
			TTL   int    `json:"ttl"` // seconds
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Key == "" {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}

		s.Set(req.Key, req.Value, req.TTL)
		w.WriteHeader(http.StatusOK)
	})

	// GET /get?key=
	http.HandleFunc("/get", func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("key")
		if key == "" {
			http.Error(w, "key required", http.StatusBadRequest)
			return
		}

		value, ok := s.Get(key)
		if !ok {
			http.NotFound(w, r)
			return
		}

		json.NewEncoder(w).Encode(map[string]string{
			"value": value,
		})
	})

	// DELETE /delete?key=
	http.HandleFunc("/delete", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		key := r.URL.Query().Get("key")
		if key == "" {
			http.Error(w, "key required", http.StatusBadRequest)
			return
		}

		s.Delete(key)
		w.WriteHeader(http.StatusOK)
	})

	log.Println("KV store running on :8080")
	http.ListenAndServe(":8080", nil)
}
