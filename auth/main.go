package main

import (
    "database/sql"
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "os"
    "time"

    "github.com/golang-jwt/jwt/v5"
    "github.com/gorilla/mux"
    _ "github.com/lib/pq"
)

var (
    db      *sql.DB
    jwtKey  []byte
    tokenTTL = time.Minute * 30
)

type Credentials struct {
    Username string `json:"username"`
    Password string `json:"password"`
}

type TokenResp struct {
    Token string `json:"token"`
}

func main() {
    // load from env
    jwtKey = []byte(getenv("JWT_SECRET", "verybadsecret"))
    pgURL := getenv("DATABASE_URL", "postgres://postgres:password@postgres:5432/app?sslmode=disable")

    var err error
    db, err = sql.Open("postgres", pgURL)
    if err != nil {
        log.Fatalf("db open: %v", err)
    }
    if err = db.Ping(); err != nil {
        log.Fatalf("db ping: %v", err)
    }

    r := mux.NewRouter()
    r.HandleFunc("/health", healthHandler).Methods("GET")
    r.HandleFunc("/auth/token", tokenHandler).Methods("POST")
    r.HandleFunc("/auth/validate", validateHandler).Methods("POST")

    srvAddr := getenv("ADDR", ":8080")
    srv := &http.Server{
        Addr:    srvAddr,
        Handler: r,
    }

    log.Printf("auth service listening %s", srvAddr)
    log.Fatal(srv.ListenAndServe())
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
    json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func tokenHandler(w http.ResponseWriter, r *http.Request) {
    var creds Credentials
    if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
        http.Error(w, "bad request", http.StatusBadRequest)
        return
    }

    // verify user: very minimal — please hash passwords in production
    var dbPass string
    err := db.QueryRow("SELECT password_hash FROM users WHERE username=$1", creds.Username).Scan(&dbPass)
    if err != nil {
        http.Error(w, "invalid credentials", http.StatusUnauthorized)
        return
    }

    // NOTE: replace this with bcrypt.CompareHashAndPassword in production
    if creds.Password != dbPass {
        http.Error(w, "invalid credentials", http.StatusUnauthorized)
        return
    }

    // Create token
    now := time.Now()
    claims := jwt.RegisteredClaims{
        Subject:   creds.Username,
        IssuedAt:  jwt.NewNumericDate(now),
        ExpiresAt: jwt.NewNumericDate(now.Add(tokenTTL)),
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    signed, err := token.SignedString(jwtKey)
    if err != nil {
        http.Error(w, "internal error", http.StatusInternalServerError)
        return
    }
    json.NewEncoder(w).Encode(TokenResp{Token: signed})
}

func validateHandler(w http.ResponseWriter, r *http.Request) {
    type treq struct {
        Token string `json:"token"`
    }
    var tr treq
    if err := json.NewDecoder(r.Body).Decode(&tr); err != nil {
        http.Error(w, "bad request", http.StatusBadRequest)
        return
    }

    token, err := jwt.Parse(tr.Token, func(token *jwt.Token) (interface{}, error) {
        return jwtKey, nil
    })
    if err != nil || !token.Valid {
        http.Error(w, "invalid token", http.StatusUnauthorized)
        return
    }
    json.NewEncoder(w).Encode(map[string]string{"status": "valid"})
}

func getenv(k, d string) string {
    if v := os.Getenv(k); v != "" {
        return v
    }
    return d
}
