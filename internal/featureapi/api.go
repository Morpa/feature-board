package featureapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

type Feature struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Votes       int    `json:"votes"`
}

type API struct {
	DB *pgxpool.Pool
}

func New(ctx context.Context) (*API, error) {
	if os.Getenv("DATABASE_URL") == "" {
		if err := godotenv.Load(); err != nil {
			return nil, err
		}
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return nil, errors.New("DATABASE_URL is not set")
	}

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	return &API{DB: pool}, nil
}

func respond(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func fail(w http.ResponseWriter, status int, message string) {
	respond(w, status, map[string]string{"error": message})
}

func (a *API) List(w http.ResponseWriter, r *http.Request) {
	rows, err := a.DB.Query(r.Context(), "SELECT id, title, description, votes FROM features ORDER BY votes DESC, id DESC")
	if err != nil {
		fail(w, http.StatusInternalServerError, "Failed to query features")
		return
	}
	defer rows.Close()

	features := []Feature{}
	for rows.Next() {
		var f Feature
		if err := rows.Scan(&f.ID, &f.Title, &f.Description, &f.Votes); err != nil {
			fail(w, http.StatusInternalServerError, "Failed to scan feature")
			return
		}
		features = append(features, f)
	}
	if rows.Err() != nil {
		fail(w, http.StatusInternalServerError, "Failed to iterate over features")
		return
	}

	respond(w, http.StatusOK, features)
}

func (a *API) Create(w http.ResponseWriter, r *http.Request) {
	var f Feature

	r.Body = http.MaxBytesReader(w, r.Body, 16385)

	if err := json.NewDecoder(r.Body).Decode(&f); err != nil {
		fail(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	f.Title = strings.TrimSpace(f.Title)
	f.Description = strings.TrimSpace(f.Description)

	if f.Title == "" || utf8.RuneCountInString(f.Title) > 150 || f.Description == "" || utf8.RuneCountInString(f.Description) > 2000 {
		fail(w, http.StatusBadRequest, "Invalid feature data")
		return
	}

	err := a.DB.QueryRow(r.Context(), `INSERT INTO features (title, description)
		VALUES ($1, $2) RETURNING id, votes`, f.Title, f.Description).Scan(&f.ID, &f.Votes)

	if err != nil {
		fail(w, http.StatusInternalServerError, "Failed to create feature")
		return
	}

	respond(w, http.StatusOK, f)
}

func (a *API) Vote(w http.ResponseWriter, r *http.Request) {
	var input struct {
		ID int `json:"id"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&input); err != nil || input.ID <= 0 {
		fail(w, http.StatusBadRequest, "Invalid vote data")
		return
	}

	var f Feature
	err := a.DB.QueryRow(r.Context(), `UPDATE features SET votes = votes + 1
		WHERE id = $1 RETURNING id, title, description, votes`, input.ID).Scan(&f.ID, &f.Title, &f.Description, &f.Votes)

	if errors.Is(err, pgx.ErrNoRows) {
		fail(w, http.StatusNotFound, "Feature not found")
		return
	}

	if err != nil {
		fail(w, http.StatusInternalServerError, "It was not possible to vote")
		return
	}

	respond(w, http.StatusOK, f)
}
