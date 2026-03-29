package handlers

import (
	"net/http"
	cash "shortner/cash"
	db "shortner/db"
)

func GetShortURLWrapper(cash cash.Cash, db db.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		GetShortURL(w, r, cash, db)

	}
}
func GetShortURL(w http.ResponseWriter, r *http.Request, cash cash.Cash, db db.DB) {

	URL := r.Header.Get("url")

}
func MakeShortURL(URL string, cash cash.Cash, db db.DB) (string, error) {

}
