package utility

import "net/http"

func SendError(w http.ResponseWriter, code int, text string) {
	w.WriteHeader(code)
}
