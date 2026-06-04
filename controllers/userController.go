package controllers

import (
	"database/sql"
	"encoding/json"
	db "myproject/config"
	"myproject/helpers"
	"net/http"
)

type User struct {
	UserID    int    `json:"user_id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	CreatedAt string `json:"created_at"`
}

type NewUser struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func GetUsers(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	ctx := r.Context()

	query := "SELECT user_id, name, email, created_at FROM users"

	rows, err := db.DB.QueryContext(ctx, query)

	if err != nil {

		helpers.SendInternalError(w, "failed to fetch users", err)
		return
	}

	defer rows.Close()

	var users []User

	for rows.Next() {

		var user User

		err := rows.Scan(
			&user.UserID,
			&user.Name,
			&user.Email,
			&user.CreatedAt,
		)

		if err != nil {

			helpers.SendBadRequest(w, "failed to fetch users", err)
			return
		}

		users = append(users, user)
	}

	 helpers.SendOK(
        w,
        "users fetched successfully",
        users,
    )
}

func GetUserByID(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	id := r.FormValue("id")

	if(id==""){

		helpers.SendBadRequest(w, "User ID is required", nil)
		return
	}

	query := "SELECT user_id, name, email, created_at FROM users WHERE user_id = ?"

	var user User

	err := db.DB.QueryRow(query, id).Scan(
		&user.UserID,
		&user.Name,
		&user.Email,
		&user.CreatedAt,
	)

	if err != nil {

		if err == sql.ErrNoRows {

			helpers.SendNotFound(
				w,
				"user not found",
				err,
			)
			return
		}

		helpers.SendInternalError(
			w,
			"failed to fetch user",
			err,
		)
		return
	}

	helpers.SendOK(
		w,
		"user fetched successfully",
		user,
	)
}

// func GetUserByID(w http.ResponseWriter, r *http.Request) {

// 	w.Header().Set("Content-Type", "application/json")

// 	params := mux.Vars(r)

// 	id := params["id"]

// 	query := "SELECT user_id, name, email, created_at FROM users WHERE user_id = ?"

// 	var user User

// 	err := db.DB.QueryRow(query, id).Scan(
// 		&user.UserID,
// 		&user.Name,
// 		&user.Email,
// 		&user.CreatedAt,
// 	)

// 	if err != nil {

// 		if err == sql.ErrNoRows {

// 			helpers.SendNotFound(
// 				w,
// 				"user not found",
// 				err,
// 			)
// 			return
// 		}

// 		helpers.SendInternalError(
// 			w,
// 			"failed to fetch user",
// 			err,
// 		)
// 		return
// 	}

// 	helpers.SendOK(
// 		w,
// 		"user fetched successfully",
// 		user,
// 	)
// }

func CreateUser( w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var req NewUser

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		helpers.SendBadRequest(w, "Invalid JSON data", err)
		return
	}

	if(req.Name == "" || req.Email == ""){
		helpers.SendBadRequest(w, "Name and Email are required", nil)
		return
	}

	var existingID int

	err = db.DB.QueryRow("SELECT user_id FROM users WHERE email = ?", req.Email).Scan(&existingID)
	if err == nil {
		helpers.SendBadRequest(w, "User with this email already exists", nil)
		return
	}

	if(err != sql.ErrNoRows){
		helpers.SendInternalError(w, "Failed to check existing user", err)
		return
	}

	query := "INSERT INTO users (name, email) VALUES (?, ?)"

	result, err := db.DB.Exec(query, req.Name, req.Email)
	if err != nil {
		helpers.SendInternalError(w, "Failed to create user", err)
		return
	}

	userID, err := result.LastInsertId()
	if err != nil {
		helpers.SendInternalError(w, "Failed to get created user ID", err)
		return
	}

	helpers.SendCreated(w, "User created successfully", map[string]interface{}{
		"user_id": userID,
		"name":    req.Name,
		"email":   req.Email,
	})
}