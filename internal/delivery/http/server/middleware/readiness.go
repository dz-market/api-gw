package middleware

import "net/http"

func Readiness(ready func() bool) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				if !ready() {
					w.WriteHeader(http.StatusServiceUnavailable)

					return
				}

				next.ServeHTTP(w, r)
			},
		)
	}
}
