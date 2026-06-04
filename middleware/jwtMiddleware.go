package middleware

import (
	"net/http"
	"os"
	"strings"

	"myproject/helpers"

	"github.com/golang-jwt/jwt/v5"
)

func JWTAuth(next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		authHeader := r.Header.Get("Authorization")

		if authHeader == "" {

			helpers.SendUnauthorized(
				w,
				"missing token",
				nil,
			)
			return
		}

		// Bearer TOKEN
		tokenString := strings.Replace(
			authHeader,
			"Bearer ",
			"",
			1,
		)

		token, err := jwt.Parse(
			tokenString,
			func(token *jwt.Token) (interface{}, error) {

				return []byte(os.Getenv("JWT_SECRET")), nil
			},
		)

		if err != nil || !token.Valid {

			helpers.SendUnauthorized(
				w,
				"invalid token",
				err,
			)
			return
		}

		next.ServeHTTP(w, r)
	})
}