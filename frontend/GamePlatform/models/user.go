package models

type User struct {
	ID       int    `json:"id"`
	Login    string `json:"login"`
	Password string `json:"-"`
	Discord  string `json:"discord"`
	Role     int    `json:"role"`
}
