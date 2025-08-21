package respond

import (
	"net/http"

	"lesson/app"
)

func WriteAppError(w http.ResponseWriter, r *http.Request, err error) {
	if code, ok := app.CodeOf(err); ok {
		switch code {
		case app.CodeInvalid:
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		case app.CodeNotFound:
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		case app.CodeConflict:
			http.Error(w, err.Error(), http.StatusConflict)
			return
		default:
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
	}
	http.Error(w, "internal error", http.StatusInternalServerError)
}
