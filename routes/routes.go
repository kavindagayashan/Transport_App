package routes

import (
	"myproject/controllers"
	"myproject/middleware"
	"net/http"

	"github.com/gorilla/mux"
)

func RegisterRoutes(r *mux.Router) {

	r.HandleFunc("/user/getusers", controllers.GetUsers).Methods("GET")
	r.HandleFunc("/user/getuserbyid", controllers.GetUserByID).Methods("GET")
	//r.HandleFunc("/user/newuser", controllers.CreateUser).Methods("POST")
	//r.HandleFunc("/auth/register", controllers.Register).Methods("POST")
	//r.HandleFunc("/auth/login", controllers.Login).Methods("POST")
	//r.HandleFunc("/auth/refresh", controllers.RefreshToken).Methods("POST")
	//r.HandleFunc("/auth/logout", controllers.Logout).Methods("POST")

	r.Handle("/auth/register",middleware.NormalizeRequestBody(http.HandlerFunc(controllers.Register))).Methods("POST")
	r.Handle("/auth/login", middleware.NormalizeRequestBody(http.HandlerFunc(controllers.Login))).Methods("POST")
	r.Handle("/auth/refresh", middleware.NormalizeRequestBody(http.HandlerFunc(controllers.RefreshToken))).Methods("POST")
	r.Handle("/auth/logout", middleware.NormalizeRequestBody(http.HandlerFunc(controllers.Logout))).Methods("POST")
	r.Handle("/auth/verifyotp", middleware.NormalizeRequestBody(http.HandlerFunc(controllers.VerifyOTP))).Methods("POST")

	//r.Handle("/user/getusers",middleware.JWTAuth(http.HandlerFunc(controllers.GetUsers))).Methods("GET")
	r.Handle("/user/newuser",middleware.JWTAuth(middleware.NormalizeRequestBody(http.HandlerFunc(controllers.CreateUser)))).Methods("POST")
}