package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	_ "github.com/jackc/pgx/v5/stdlib"
	"golang.org/x/crypto/bcrypt"
)

type app struct {
	db     *sql.DB
	jwtKey []byte
}

type User struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	CreatedAt string `json:"createdAt"`
}

type Drawing struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Author    string `json:"author"`
	DataURL   string `json:"dataUrl"`
	CreatedAt string `json:"createdAt"`
}

type authResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}

type registerRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type saveRequest struct {
	Title   string `json:"title"`
	DataURL string `json:"dataUrl"`
}

func main() {
	loadEnvFile()
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/drawing_tool?sslmode=disable"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Println("WARNING: JWT_SECRET is not set. Using insecure default key.")
		jwtSecret = "change-this-secret"
	}

	db, err := sql.Open("pgx", dbURL)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	if err := db.Ping(); err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	if err := ensureSchema(db); err != nil {
		log.Fatalf("failed to initialize database schema: %v", err)
	}

	app := &app{db: db, jwtKey: []byte(jwtSecret)}

	mux := http.NewServeMux()
	mux.HandleFunc("/api/auth/register", app.withCORS(app.handleRegister))
	mux.HandleFunc("/api/auth/login", app.withCORS(app.handleLogin))
	mux.HandleFunc("/api/auth/me", app.withCORS(app.authGuard(app.handleMe)))
	mux.HandleFunc("/api/drawings", app.withCORS(app.handleDrawings))
	mux.HandleFunc("/api/drawings/", app.withCORS(app.handleDrawingByID))

	addr := ":8080"
	log.Printf("drawing backend listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func (a *app) withCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		enableCORS(w)
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next(w, r)
	}
}

func (a *app) authGuard(next func(http.ResponseWriter, *http.Request, int)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, err := a.requireAuth(r)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}
		next(w, r, userID)
	}
}

func enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
}

func loadEnvFile() {
	if _, err := os.Stat(".env"); err != nil {
		return
	}

	content, err := os.ReadFile(".env")
	if err != nil {
		return
	}

	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		os.Setenv(key, value)
	}
}

func ensureSchema(db *sql.DB) error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id SERIAL PRIMARY KEY,
			name TEXT,
			email TEXT NOT NULL UNIQUE,
			password_hash TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);`,
		`CREATE TABLE IF NOT EXISTS drawings (
			id SERIAL PRIMARY KEY,
			user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			title TEXT NOT NULL,
			author TEXT NOT NULL,
			data_url TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);`,
		`CREATE INDEX IF NOT EXISTS idx_drawings_user_id ON drawings(user_id);`,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	for _, q := range queries {
		if _, err := db.ExecContext(ctx, q); err != nil {
			return err
		}
	}
	return nil
}

func (a *app) handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	req.Name = strings.TrimSpace(req.Name)
	req.Password = strings.TrimSpace(req.Password)

	if req.Email == "" || req.Password == "" {
		http.Error(w, "email and password are required", http.StatusBadRequest)
		return
	}

	if req.Name == "" {
		req.Name = req.Email
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "failed to secure password", http.StatusInternalServerError)
		return
	}

	var user User
	query := `INSERT INTO users (name, email, password_hash) VALUES ($1, $2, $3) RETURNING id, name, email, created_at`
	if err := a.db.QueryRow(query, req.Name, req.Email, string(hashed)).Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt); err != nil {
		if strings.Contains(err.Error(), "duplicate") {
			http.Error(w, "email already in use", http.StatusConflict)
			return
		}
		http.Error(w, "failed to create account", http.StatusInternalServerError)
		return
	}

	token, err := a.generateToken(user.ID)
	if err != nil {
		http.Error(w, "failed to create token", http.StatusInternalServerError)
		return
	}

	respondJSON(w, authResponse{Token: token, User: user})
}

func (a *app) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	req.Password = strings.TrimSpace(req.Password)
	if req.Email == "" || req.Password == "" {
		http.Error(w, "email and password are required", http.StatusBadRequest)
		return
	}

	var user User
	var hashedPassword string
	query := `SELECT id, name, email, password_hash, created_at FROM users WHERE email = $1`
	if err := a.db.QueryRow(query, req.Email).Scan(&user.ID, &user.Name, &user.Email, &hashedPassword, &user.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "invalid credentials", http.StatusUnauthorized)
			return
		}
		http.Error(w, "failed to authenticate", http.StatusInternalServerError)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(req.Password)); err != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	token, err := a.generateToken(user.ID)
	if err != nil {
		http.Error(w, "failed to create token", http.StatusInternalServerError)
		return
	}

	respondJSON(w, authResponse{Token: token, User: user})
}

func (a *app) handleMe(w http.ResponseWriter, r *http.Request, userID int) {
	var user User
	query := `SELECT id, name, email, created_at FROM users WHERE id = $1`
	if err := a.db.QueryRow(query, userID).Scan(&user.ID, &user.Name, &user.Email, &user.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "user not found", http.StatusNotFound)
			return
		}
		http.Error(w, "failed to load user", http.StatusInternalServerError)
		return
	}

	respondJSON(w, user)
}

func (a *app) handleDrawings(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		a.listDrawings(w, r)
		return
	}
	if r.Method == http.MethodPost {
		a.saveDrawing(w, r)
		return
	}
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
}

func (a *app) listDrawings(w http.ResponseWriter, r *http.Request) {
	userID, err := a.parseToken(r)
	if err != nil {
		http.Error(w, "invalid authorization token", http.StatusUnauthorized)
		return
	}
	if userID == 0 {
		respondJSON(w, []Drawing{})
		return
	}

	rows, err := a.db.Query(`SELECT id, title, author, data_url, created_at FROM drawings WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		http.Error(w, "failed to load drawings", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	drawings := []Drawing{}
	for rows.Next() {
		var drawing Drawing
		if err := rows.Scan(&drawing.ID, &drawing.Title, &drawing.Author, &drawing.DataURL, &drawing.CreatedAt); err != nil {
			http.Error(w, "failed to read drawing", http.StatusInternalServerError)
			return
		}
		drawings = append(drawings, drawing)
	}

	respondJSON(w, drawings)
}

func (a *app) saveDrawing(w http.ResponseWriter, r *http.Request) {
	userID, err := a.requireAuth(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	var req saveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON body", http.StatusBadRequest)
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	req.DataURL = strings.TrimSpace(req.DataURL)
	if req.Title == "" || req.DataURL == "" {
		http.Error(w, "title and dataUrl are required", http.StatusBadRequest)
		return
	}

	var author string
	if err := a.db.QueryRow(`SELECT COALESCE(name, email) FROM users WHERE id = $1`, userID).Scan(&author); err != nil {
		http.Error(w, "failed to resolve user", http.StatusInternalServerError)
		return
	}

	var drawing Drawing
	query := `INSERT INTO drawings (user_id, title, author, data_url) VALUES ($1, $2, $3, $4) RETURNING id, created_at`
	if err := a.db.QueryRow(query, userID, req.Title, author, req.DataURL).Scan(&drawing.ID, &drawing.CreatedAt); err != nil {
		http.Error(w, "failed to save drawing", http.StatusInternalServerError)
		return
	}
	drawing.Title = req.Title
	drawing.Author = author
	drawing.DataURL = req.DataURL

	w.WriteHeader(http.StatusCreated)
	respondJSON(w, drawing)
}

func (a *app) handleDrawingByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id := strings.TrimPrefix(r.URL.Path, "/api/drawings/")
	if id == "" {
		http.Error(w, "missing drawing id", http.StatusBadRequest)
		return
	}

	drawingID, err := strconv.Atoi(id)
	if err != nil {
		http.Error(w, "invalid drawing id", http.StatusBadRequest)
		return
	}

	var drawing Drawing
	query := `SELECT id, title, author, data_url, created_at FROM drawings WHERE id = $1`
	if err := a.db.QueryRow(query, drawingID).Scan(&drawing.ID, &drawing.Title, &drawing.Author, &drawing.DataURL, &drawing.CreatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			http.Error(w, "drawing not found", http.StatusNotFound)
			return
		}
		http.Error(w, "failed to load drawing", http.StatusInternalServerError)
		return
	}

	respondJSON(w, drawing)
}

func (a *app) parseToken(r *http.Request) (int, error) {
	authorization := r.Header.Get("Authorization")
	if authorization == "" {
		return 0, nil
	}

	parts := strings.Fields(authorization)
	if len(parts) != 2 || parts[0] != "Bearer" {
		return 0, errors.New("invalid authorization header")
	}

	claims := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(parts[1], claims, func(token *jwt.Token) (any, error) {
		return a.jwtKey, nil
	})
	if err != nil {
		return 0, err
	}
	if !token.Valid {
		return 0, errors.New("invalid token")
	}
	if claims.Subject == "" {
		return 0, errors.New("invalid token subject")
	}

	userID, err := strconv.Atoi(claims.Subject)
	if err != nil {
		return 0, err
	}
	return userID, nil
}

func (a *app) requireAuth(r *http.Request) (int, error) {
	userID, err := a.parseToken(r)
	if err != nil {
		return 0, err
	}
	if userID == 0 {
		return 0, errors.New("authorization required")
	}
	return userID, nil
}

func (a *app) generateToken(userID int) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject:   strconv.Itoa(userID),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(30 * 24 * time.Hour)),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(a.jwtKey)
}

func respondJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}
