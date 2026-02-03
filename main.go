package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"time"
)

type GameState struct {
	Level       int `json:"level"`
	MaxNumber   int `json:"maxNumber"`
	Secret      int `json:"-"`
	GuessesLeft int `json:"guessesLeft"`
	Score       int `json:"score"`
}

var game GameState

func resetLevel(level int) {
	game.Level = level
	game.MaxNumber = level * 100
	game.Secret = rand.Intn(game.MaxNumber) + 1
	game.GuessesLeft = 10
}

func startHandler(w http.ResponseWriter, r *http.Request) {
	game.Score = 0
	resetLevel(1)
	json.NewEncoder(w).Encode(game)
}

func guessHandler(w http.ResponseWriter, r *http.Request) {
	type GuessRequest struct {
		Guess int `json:"guess"`
	}

	var req GuessRequest
	json.NewDecoder(r.Body).Decode(&req)

	game.GuessesLeft--

	response := make(map[string]interface{})

	if req.Guess == game.Secret {

		game.Score += 100 * game.Level

		response["result"] = "correct"

		if game.Level == 5 {
			response["message"] = "🎉 You beat all 5 levels!"
			response["finished"] = true
		} else {
			resetLevel(game.Level + 1)
			response["message"] = fmt.Sprintf("✅ Correct! Welcome to Level %d!", game.Level)
		}

	} else if game.GuessesLeft <= 0 {

		response["result"] = "gameover"
		response["message"] = "❌ Game Over! Restarting..."

		game.Score = 0
		resetLevel(1)

	} else if req.Guess < game.Secret {

		response["result"] = "wrong"
		response["message"] = "⬆ Higher!"

	} else {

		response["result"] = "wrong"
		response["message"] = "⬇ Lower!"
	}

	response["level"] = game.Level
	response["maxNumber"] = game.MaxNumber
	response["guessesLeft"] = game.GuessesLeft
	response["score"] = game.Score

	json.NewEncoder(w).Encode(response)
}

func main() {
	rand.Seed(time.Now().UnixNano())

	http.Handle("/", http.FileServer(http.Dir("./static")))

	http.HandleFunc("/start", startHandler)
	http.HandleFunc("/guess", guessHandler)

	fmt.Println("Game running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
