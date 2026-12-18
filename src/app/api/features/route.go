package route

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/Morpa/feature-board/internal/featureapi"
)

var (
	mu  sync.Mutex
	api *featureapi.API
)

func getAPI() (*featureapi.API, error) {
	mu.Lock()
	defer mu.Unlock()

	if api != nil {
		return api, nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var err error
	api, err := featureapi.New(ctx)
	return api, err
}

func GET(w http.ResponseWriter, r *http.Request) {
	a, err := getAPI()
	if err != nil {
		http.Error(w, "Database unavailable", 503)
		return
	}

	a.List(w, r)
}

func POST(w http.ResponseWriter, r *http.Request) {
	a, err := getAPI()
	if err != nil {
		http.Error(w, "Database unavailable", 503)
		return
	}

	a.Create(w, r)
}

func PATCH(w http.ResponseWriter, r *http.Request) {
	a, err := getAPI()
	if err != nil {
		http.Error(w, "Database unavailable", 503)
		return
	}

	a.Vote(w, r)
}
