package handlers

import (
	"crypto/rand"
	"gameplatform/config"
	"gameplatform/games"
	"log"
	"math/big"
	"net/http"
	"strconv"
)

func RollHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	login := config.SessionManager.GetString(r.Context(), "login")
	if login == "" {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	// Начинаем транзакцию, чтобы два одновременных запроса
	// не смогли переместить одного игрока дважды.
	tx, err := config.DB.Begin(r.Context())
	if err != nil {
		log.Println("Ошибка начала транзакции:", err)
		http.Error(w, "Не удалось выполнить бросок", http.StatusInternalServerError)
		return
	}
	defer tx.Rollback(r.Context())

	var currentPosition int
	var mustSpin bool

	err = tx.QueryRow(
		r.Context(),
		"SELECT map_point, must_spin FROM users WHERE login = $1 FOR UPDATE",
		login,
	).Scan(&currentPosition, &mustSpin)

	if err != nil {
		log.Println("Ошибка получения позиции игрока:", err)
		http.Error(w, "Не удалось найти игрока", http.StatusInternalServerError)
		return
	}

	// Нельзя бросать кубик, пока не выполнена рулетка.
	if mustSpin {
		http.Redirect(w, r, "/roulette", http.StatusSeeOther)
		return
	}

	// Генерируем случайное число от 1 до 6 на сервере.
	randomNumber, err := rand.Int(rand.Reader, big.NewInt(6))
	if err != nil {
		log.Println("Ошибка генерации броска:", err)
		http.Error(w, "Не удалось бросить кубик", http.StatusInternalServerError)
		return
	}

	diceRoll := int(randomNumber.Int64()) + 1

	// Перемещаем игрока по кругу из восьми точек.
	newPosition := ((currentPosition - 1 + diceRoll) % 10) + 1

	_, err = tx.Exec(
		r.Context(),
		`UPDATE users
		 SET map_point = $1, must_spin = TRUE
		 WHERE login = $2`,
		newPosition,
		login,
	)

	if err != nil {
		log.Println("Ошибка обновления позиции:", err)
		http.Error(w, "Не удалось сохранить новую позицию", http.StatusInternalServerError)
		return
	}

	if err := tx.Commit(r.Context()); err != nil {
		log.Println("Ошибка сохранения броска:", err)
		http.Error(w, "Не удалось сохранить результат броска", http.StatusInternalServerError)
		return
	}

	http.Redirect(
		w,
		r,
		"/?roll="+strconv.Itoa(diceRoll),
		http.StatusSeeOther,
	)
}

func RouletteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	data := getPageData(r)

	data["Games"] = []string{}
	data["PlayerPosition"] = 0
	data["PlayerGenre"] = ""
	data["MustSpin"] = false

	// Неавторизованным пользователям показываем страницу входа.
	if !data["LoggedIn"].(bool) {
		err := templates.ExecuteTemplate(w, "roulette.html", data)
		if err != nil {
			log.Println("Ошибка загрузки рулетки:", err)
			http.Error(w, "Ошибка загрузки страницы", http.StatusInternalServerError)
		}
		return
	}

	login := data["Login"].(string)

	var position int
	var mustSpin bool

	err := config.DB.QueryRow(
		r.Context(),
		"SELECT map_point, must_spin FROM users WHERE login = $1",
		login,
	).Scan(&position, &mustSpin)

	if err != nil {
		log.Println("Ошибка получения позиции игрока:", err)
		http.Error(w, "Не удалось загрузить данные игрока", http.StatusInternalServerError)
		return
	}

	data["PlayerPosition"] = position
	data["MustSpin"] = mustSpin

	// Получаем жанр текущей точки.
	var genre string

	err = config.DB.QueryRow(
		r.Context(),
		"SELECT map_genre FROM maps WHERE map_point = $1",
		position,
	).Scan(&genre)

	if err != nil {
		log.Println("Ошибка получения жанра:", err)
		http.Error(w, "Не удалось определить жанр точки", http.StatusInternalServerError)
		return
	}

	data["PlayerGenre"] = genre

	// Игры доступны только после броска кубика.
	if mustSpin {
		data["Games"] = games.ForGenre(genre)
	}

	err = templates.ExecuteTemplate(w, "roulette.html", data)
	if err != nil {
		log.Println("Ошибка загрузки рулетки:", err)
		http.Error(w, "Ошибка загрузки страницы", http.StatusInternalServerError)
	}
}
