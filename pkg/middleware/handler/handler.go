package handler

import (
	"context"
	"log/slog"
	"net/http"
)

type ctxKey string

const (
	ctxKeyFormat    ctxKey = "format"
)

func CORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Content-Type", "application/json; charset=utf-8")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func Recoverer(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			defer func() {
				if rec := recover(); rec != nil {
					logger.Error("panic recovered, %v", rec)
					http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				}
			}()
			next.ServeHTTP(w, r)
		})
	}
}

func URLFormat(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		var fmtVal string
		switch {
		case len(path) > 5 && path[len(path)-5:] == ".json":
			fmtVal = "json"
			r2 := *r
			r2.URL.Path = path[:len(path)-5]
			ctx := context.WithValue(r2.Context(), ctxKeyFormat, fmtVal)
			next.ServeHTTP(w, r2.WithContext(ctx))
			return
		case len(path) > 4 && path[len(path)-4:] == ".xml":
			fmtVal = "xml"
			r2 := *r
			r2.URL.Path = path[:len(path)-4]
			ctx := context.WithValue(r2.Context(), ctxKeyFormat, fmtVal)
			next.ServeHTTP(w, r2.WithContext(ctx))
			return
		default:
			ctx := context.WithValue(r.Context(), ctxKeyFormat, "")
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}
	})
}

func MethodOnly(method string, h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			w.Header().Set("Allow", method)
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
			return
		}
		h.ServeHTTP(w, r)
	})
}

func Chain(h http.Handler, mws ...func(http.Handler) http.Handler) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

