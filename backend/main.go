package main

import (
	"crypto/rand"
	"encoding/json"
	"html/template"
	"log"
	"math/big"
	"net/http"
	"os"
	"strconv"
	"strings"

	"gameplatform/config"
	"gameplatform/handlers"
)

var templates = template.Must(
	template.ParseGlob("../frontend/html/*.html"),
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	data := getPageData(r)

	// Загружаем жанры восьми точек игрового поля.
	rows, err := config.DB.Query(
		r.Context(),
		"SELECT map_point, map_genre FROM maps ORDER BY map_point",
	)
	if err != nil {
		log.Println("Ошибка загрузки игрового поля:", err)
		http.Error(w, "Не удалось загрузить игровое поле", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	// Всегда передаём шаблону восемь элементов.
	mapGenres := make([]string, 10)

	for rows.Next() {
		var point int
		var genre string

		if err := rows.Scan(&point, &genre); err != nil {
			log.Println("Ошибка чтения точки карты:", err)
			http.Error(w, "Ошибка чтения игрового поля", http.StatusInternalServerError)
			return
		}

		if point >= 1 && point <= 10 {
			mapGenres[point-1] = genre
		}
	}

	if err := rows.Err(); err != nil {
		log.Println("Ошибка обработки точек карты:", err)
		http.Error(w, "Ошибка загрузки игрового поля", http.StatusInternalServerError)
		return
	}

	data["MapGenres"] = mapGenres

	// Загружаем позицию и состояние игрока.
	if data["LoggedIn"].(bool) {
		login := data["Login"].(string)

		var position int
		var mustSpin bool

		err := config.DB.QueryRow(
			r.Context(),
			"SELECT map_point, must_spin FROM users WHERE login = $1",
			login,
		).Scan(&position, &mustSpin)

		if err != nil {
			log.Println("Ошибка загрузки игрока:", err)
			http.Error(w, "Не удалось загрузить данные игрока", http.StatusInternalServerError)
			return
		}

		data["PlayerPosition"] = position
		data["MustSpin"] = mustSpin
	} else {
		data["PlayerPosition"] = 0
		data["MustSpin"] = false
	}

	// Показываем результат последнего броска после перенаправления.
	rollResult, err := strconv.Atoi(r.URL.Query().Get("roll"))
	if err == nil && rollResult >= 1 && rollResult <= 6 {
		data["RollResult"] = rollResult
	} else {
		data["RollResult"] = 0
	}

	err = templates.ExecuteTemplate(w, "index.html", data)
	if err != nil {
		log.Println("Ошибка загрузки главной страницы:", err)
		http.Error(w, "Ошибка загрузки страницы", http.StatusInternalServerError)
	}
}

func getPageData(r *http.Request) map[string]interface{} {
	login := config.SessionManager.GetString(r.Context(), "login")

	return map[string]interface{}{
		"LoggedIn": login != "",
		"Login":    login,
	}
}

func rollHandler(w http.ResponseWriter, r *http.Request) {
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

func loadGamesForGenre(genre string) ([]string, error) {
	content, err := os.ReadFile("games.txt")
	if err != nil {
		return nil, err
	}

	var games []string

	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		gameGenre, gameName, found := strings.Cut(line, "|")
		if !found {
			continue
		}

		gameGenre = strings.TrimSpace(gameGenre)
		gameName = strings.TrimSpace(gameName)

		if gameGenre == genre && gameName != "" {
			games = append(games, gameName)
		}
	}

	return games, nil
}

func rouletteHandler(w http.ResponseWriter, r *http.Request) {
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
		games, err := loadGamesForGenre(genre)
		if err != nil {
			log.Println("Ошибка загрузки игр:", err)
			http.Error(w, "Не удалось загрузить список игр", http.StatusInternalServerError)
			return
		}

		data["Games"] = games
	}

	err = templates.ExecuteTemplate(w, "roulette.html", data)
	if err != nil {
		log.Println("Ошибка загрузки рулетки:", err)
		http.Error(w, "Ошибка загрузки страницы", http.StatusInternalServerError)
	}
}

func selectGameHandler(w http.ResponseWriter, r *http.Request) {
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

	games, err := loadGamesForGenre(genre)
	if err != nil {
		http.Error(w, "Не удалось загрузить игры", http.StatusInternalServerError)
		return
	}

	if len(games) == 0 {
		http.Error(w, "В этом жанре пока нет игр", http.StatusConflict)
		return
	}

	randomIndex, err := rand.Int(
		rand.Reader,
		big.NewInt(int64(len(games))),
	)
	if err != nil {
		http.Error(w, "Не удалось выбрать игру", http.StatusInternalServerError)
		return
	}

	selectedGame := games[randomIndex.Int64()]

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

func main() {
	err := config.ConnectDatabase()
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Подключение к PostgreSQL успешно!")

	config.InitSessions()

	mux := http.NewServeMux()

	mux.Handle(
		"/frontend/",
		http.StripPrefix(
			"/frontend/",
			http.FileServer(http.Dir("../frontend")),
		),
	)

	mux.HandleFunc("/", homeHandler)
	mux.HandleFunc("/roll", rollHandler)
	mux.HandleFunc("/roulette", rouletteHandler)
	mux.HandleFunc("/register", handlers.RegisterHandler)
	mux.HandleFunc("/login", handlers.LoginHandler)
	mux.HandleFunc("/logout", handlers.LogoutHandler)
	mux.HandleFunc("/select-game", selectGameHandler)

	handler := config.SessionManager.LoadAndSave(mux)

	log.Println("Server started: http://localhost:8080")

	err = http.ListenAndServe(":8080", handler)
	if err != nil {
		log.Fatal(err)
	}
}
