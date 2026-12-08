package handlers

import (
	"gameplatform/config"
	"html/template"
	"net/http"
)

var templates = template.Must(
	template.ParseGlob("../frontend/html/*.html"),
)

func getPageData(r *http.Request) map[string]interface{} {
	login := config.SessionManager.GetString(r.Context(), "login")

	return map[string]interface{}{
		"LoggedIn": login != "",
		"Login":    login,
	}
}
