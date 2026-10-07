//go:build ignore

// Sign-up check with a real-time Receita Federal lookup.
// Usage: CPFHUB_API_KEY=your_key go run examples/real_world_onboarding.go
// Then: curl -X POST localhost:8080/verify -d '{"cpf":"12345678909","birthDate":"15/06/1990"}'
package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"

	"github.com/cpfhub/cpfhub-go"
)

var client = cpfhub.New(os.Getenv("CPFHUB_API_KEY"))

func verify(w http.ResponseWriter, r *http.Request) {
	var in struct {
		CPF       string `json:"cpf"`
		BirthDate string `json:"birthDate"` // DD/MM/AAAA
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	// 1.5 credits, only on success; about 1 s typical; 60 s client timeout.
	res, err := client.LookupRealtime(r.Context(), in.CPF, in.BirthDate)
	switch {
	case errors.Is(err, cpfhub.ErrUnprocessable):
		// Birth date does not match Receita Federal records (not billed).
		http.Error(w, "birth_date_mismatch", http.StatusUnprocessableEntity)
		return
	case errors.Is(err, cpfhub.ErrTimeout):
		// May have completed and been billed: do not retry automatically.
		http.Error(w, "verification_timeout", http.StatusGatewayTimeout)
		return
	case err != nil:
		http.Error(w, "verification_failed", http.StatusBadGateway)
		return
	}

	// Decide on Situation. DeathYear nil is NOT proof of life.
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"approved":  res.Situation == "REGULAR",
		"situation": res.Situation,
		"name":      res.Name,
	})
}

func main() {
	http.HandleFunc("/verify", verify)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
