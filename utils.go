package main

import (
	"strings"

	"github.com/angshumanHalder/chirpy/internal/database"
)

func replaceProfaneWords(s string) string {
	arr := []string{"kerfuffle", "sharbert", "fornax"}
	words := strings.Split(s, " ")
	for i, w := range words {
		for _, a := range arr {
			if a == strings.ToLower(w) {
				words[i] = "****"
			}
		}
	}
	return strings.Join(words, " ")
}

func getChirps(result []database.Chirp) []Chirp {
	chirps := make([]Chirp, len(result))
	for i, r := range result {
		chirps[i] = Chirp{
			ID:        r.ID,
			Body:      r.Body,
			CreatedAt: r.CreatedAt,
			UpdatedAt: r.UpdatedAt,
			UserID:    r.UserID,
		}
	}
	return chirps
}
