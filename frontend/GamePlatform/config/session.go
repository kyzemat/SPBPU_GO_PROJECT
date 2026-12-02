package config

import (
	"net/http"
	"time"

	"github.com/alexedwards/scs/v2"
)

var SessionManager = scs.New()

func InitSessions() {
	SessionManager.Lifetime = 24 * time.Hour
	SessionManager.Cookie.HttpOnly = true
	SessionManager.Cookie.Secure = false
	SessionManager.Cookie.SameSite = http.SameSiteLaxMode
}
