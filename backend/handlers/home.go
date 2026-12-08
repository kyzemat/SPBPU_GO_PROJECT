package handlers

import (
	"gameplatform/config"
	"log"
	"net/http"
	"strconv"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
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
