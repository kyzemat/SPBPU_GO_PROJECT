package handlers

import (
	"crypto/rand"
	"encoding/json"
	"gameplatform/config"
	"gameplatform/games"
	"math/big"
	"net/http"
)

func SelectGameHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	login := config.SessionManager.GetString(r.Context(), "login")
	if login == "" {
		http.Error(w, "Необходимо войти в аккаунт", http.StatusUnauthorized)
		return
	}

	tx, err := config.DB.Begin(r.Context())
	if err != nil {
		http.Error(w, "Ошибка сервера", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback(r.Context())

	var position int
	var mustSpin bool

	err = tx.QueryRow(
		r.Context(),
		"SELECT map_point, must_spin FROM users WHERE login = $1 FOR UPDATE",
		login,
	).Scan(&position, &mustSpin)

	if err != nil {
		http.Error(w, "Не удалось получить данные игрока", http.StatusInternalServerError)
		return
	}

	if !mustSpin {
		http.Error(w, "Сначала необходимо бросить кубик", http.StatusConflict)
		return
	}

	var genre string

	err = tx.QueryRow(
		r.Context(),
		"SELECT map_genre FROM maps WHERE map_point = $1",
		position,
	).Scan(&genre)

	if err != nil {
		http.Error(w, "Не удалось определить жанр", http.StatusInternalServerError)
		return
	}

	gamesList := games.ForGenre(genre)

	if len(gamesList) == 0 {
		http.Error(w, "В этом жанре пока нет игр", http.StatusConflict)
		return
	}

	randomIndex, err := rand.Int(
		rand.Reader,
		big.NewInt(int64(len(gamesList))),
	)
	if err != nil {
		http.Error(w, "Не удалось выбрать игру", http.StatusInternalServerError)
		return
	}

	selectedGame := gamesList[randomIndex.Int64()]

	_, err = tx.Exec(
		r.Context(),
		"UPDATE users SET must_spin = FALSE WHERE login = $1",
		login,
	)
	if err != nil {
		http.Error(w, "Не удалось завершить рулетку", http.StatusInternalServerError)
		return
	}

	if err := tx.Commit(r.Context()); err != nil {
		http.Error(w, "Не удалось сохранить результат", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	json.NewEncoder(w).Encode(map[string]string{
		"game": selectedGame,
	})
}
