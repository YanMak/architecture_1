package bind

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

type ctxKey[T any] struct{}

type BindFunc[T any] func(r *http.Request) (T, error)

// WithDTO вызывает bind(r), кладёт результат в контекст, при ошибке даёт 400.
func WithDTO[T any](bind BindFunc[T]) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			dto, err := bind(r)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			ctx := context.WithValue(r.Context(), ctxKey[T]{}, dto)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// DTO достаёт ранее положенный DTO.
func DTO[T any](r *http.Request) (T, bool) {
	v := r.Context().Value(ctxKey[T]{})
	if v == nil {
		var zero T
		return zero, false
	}
	dto, _ := v.(T)
	return dto, true
}

// DecodeJSONStrict — строгий JSON: запрещены лишние поля.
func DecodeJSONStrict(r *http.Request, v any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(v)
}

// Утилиты для query-парсинга
func CSV(q url.Values, key string) []string {
	var out []string
	for _, v := range q[key] {
		for _, p := range strings.Split(v, ",") {
			p = strings.TrimSpace(p)
			if p != "" {
				out = append(out, p)
			}
		}
	}
	return out
}
func Atoi(s string, def int) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return i
}
func Clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
func Max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
