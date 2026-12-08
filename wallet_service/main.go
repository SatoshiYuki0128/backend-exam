package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Account struct {
	ID           int64 `Gorm:"primaryKey"`
	Name         string
	BalanceMinor int64 `Gorm:"default:1000000"`
}

func (a Account) response() map[string]string {
	return map[string]string{
		"id":      strconv.FormatInt(a.ID, 10),
		"name":    a.Name,
		"balance": fmt.Sprintf("%d.%02d", a.BalanceMinor/100, a.BalanceMinor%100),
	}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func main() {
	db, err := gorm.Open(postgres.Open(os.Getenv("DATABASE_URL")), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}

	http.HandleFunc("POST /accounts", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Name string `json:"name"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "JSON 不合法", 400)
			return
		}

		account := Account{Name: strings.TrimSpace(req.Name)}
		if account.Name == "" {
			http.Error(w, "name 為必填", 400)
			return
		}
		if err := db.WithContext(r.Context()).Create(&account).Error; err != nil {
			http.Error(w, "internal server error", 500)
			return
		}
		writeJSON(w, 201, account.response())
	})

	http.HandleFunc("GET /accounts/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || id <= 0 {
			http.Error(w, "account ID 不合法", 400)
			return
		}

		var account Account
		if err := db.WithContext(r.Context()).First(&account, id).Error; err != nil {
			log.Print(err)
			http.Error(w, "internal server error", 500)
			return
		}

		if r.Header.Get("Accept") == "application/x-yaml" {
			w.Header().Set("Content-Type", "application/x-yaml")
			_ = yaml.NewEncoder(w).Encode(account.response())
			return
		}
		writeJSON(w, 200, account.response())
	})

	http.HandleFunc("POST /transfer", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			FromID int64  `json:"from_id,string"`
			ToID   int64  `json:"to_id,string"`
			Amount string `json:"amount"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "invalid JSON", 400)
			return
		}

		writeJSON(w, 200, nil)
	})

	log.Fatal(http.ListenAndServe(":8080", nil))
}
