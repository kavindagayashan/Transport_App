package controllers

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	db "myproject/config"
	"myproject/helpers"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

func GenerateOTP() string{
	return fmt.Sprintf("%05d", rand.Intn(100000))
}

func Register(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type", "application/json")

	type Request struct{
		Username string `json:"username"`
		Password string `json:"password"`
	}

	var req Request

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil{
		helpers.SendBadRequest(
			w,"invalid request body",err,
		)
		return
	}

	if req.Username == "" || req.Password ==""{
		helpers.SendBadRequest(
			w,"username and password are required",nil,
		)
		return
	}

	var existingUserID int

	query := "SELECT log_id FROM login WHERE username = ?"

	err = db.DB.QueryRow(query, req.Username).Scan(&existingUserID)

	if err != nil && err != sql.ErrNoRows{
		helpers.SendInternalError(
			w,"failed to check existing user",err,
		)
		return
	}

	if err == nil{
		helpers.SendBadRequest(
			w,"username already exists",nil,
		)
		return
	}
	
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password),
		bcrypt.DefaultCost,
	)

	if err != nil{
		helpers.SendInternalError(
			w,"failed to hash password",err,
		)
		return
	}

	// START TRANSACTION
	tx, err := db.DB.Begin()
	if err != nil {
		helpers.SendInternalError(w, "failed to start transaction", err)
		return
	}
	defer tx.Rollback()


	res, err := tx.Exec(
		"INSERT INTO login (username,password,created_at) VALUES (?,?,?)",
		req.Username,
		string(hashedPassword),
		time.Now(),
	)
	

	if err != nil{
		helpers.SendInternalError(
			w,"failed to register user",err,
		)
		return
	}

	userID, err := res.LastInsertId()

	if err != nil{
		helpers.SendInternalError(
			w, "failed to get user id",err,
		)
		return
	}

	otp := GenerateOTP()

	_, err = tx.Exec(
		"INSERT INTO otp_verification (user_id, otp_code, expires_at, created_at) VALUES (?, ?, ?, ?)",
		userID,
		otp,
		time.Now().Add(5*time.Minute), // OTP expires in 5 minutes
		time.Now(),
	)

	if err != nil{
		helpers.SendInternalError(
			w,"failed to save otp",err,
		)
		return
	}

	// COMMIT TRANSACTION
	if err = tx.Commit(); err != nil {
		helpers.SendInternalError(w, "failed to commit transaction", err)
		return
	}

	err = helpers.SendOTPEmail(req.Username, otp)
	if err != nil{
		helpers.SendInternalError(
			w,"failed to send otp email",err,
		)
		return
	}

	helpers.SendOK(
		w,
		"user registered successfully, otp sent",
		map[string]interface{}{
			"user_id": userID,
			"username": req.Username,
		},
	)
}


func VerifyOTP(w http.ResponseWriter, r *http.Request){

	w.Header().Set("Content-Type", "application/json")
	type Request struct{
		Username string `json:"username"`
		OTP string `json:"otp"`
	}

	var req Request

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil{
		helpers.SendBadRequest(
			w,"invalid request body",err,
		)
		return
	}

	if req.Username == "" || req.OTP == ""{
		helpers.SendBadRequest(
			w,"username and otp are required",nil,
		)
		return
	}

	var userID int
	err = db.DB.QueryRow("SELECT log_id FROM login WHERE username= ?",
		req.Username,
		).Scan(&userID)

	if err == sql.ErrNoRows{
		helpers.SendBadRequest(w, "user not found", nil)
		return
	}

	if err != nil{
		helpers.SendInternalError(w, "failed to fetch user", err)
		return
	}

	var otpID int
	var expireAt time.Time

	log.Printf("userID=%d, OTP=%s\n", userID, req.OTP)
	
	err = db.DB.QueryRow(`
		SELECT otp_id, expires_at
		FROM otp_verification
		WHERE user_id = ? AND otp_code = ?
		ORDER BY otp_id DESC
		LIMIT 1
	`, userID, req.OTP).Scan(&otpID, &expireAt)

	if err != nil {
		log.Println("OTP QUERY ERROR:", err)
		helpers.SendBadRequest(w, "invalid otp", err)
		return
	}

	if time.Now().After(expireAt){
		helpers.SendBadRequest(w, "otp expired", nil)
		return
	}

	tx, err := db.DB.Begin()
	if err != nil{
		helpers.SendInternalError(w, "failed to start transaction", err)
		return
	}
	defer tx.Rollback()

	_, err = tx.Exec("UPDATE login SET is_verified =1 WHERE log_id = ?", userID)
	if err != nil{
		helpers.SendInternalError(w, "failed to verify user", err)
		return
	}

	// Delete OTP (recommended for security)
	// _, err = tx.Exec(
	// 	"DELETE FROM otp_verification WHERE user_id = ?",
	// 	userID,
	// )
	// if err != nil {
	// 	helpers.SendInternalError(w, "failed to clear otp", err)
	// 	return
	// }

	if err = tx.Commit(); err != nil{
		helpers.SendInternalError(w, "failed to commit transaction", err)
		return
	}

	helpers.SendOK(w, "user verified successfully", 
		map[string]interface{}{
			"user_id" : userID,
			"username": req.Username,
			"verified": true,
		},
	)
}


func Login(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	type Request struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	var req Request

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {

		helpers.SendBadRequest(w, "invalid request body", err)
		return
	}

	if req.Username == "" || req.Password == "" {

		helpers.SendBadRequest(w, "username and password are required", nil)
		return
	}

	var userID int
	var username string
	var dbPassword string
	var isVerified int

	query := "SELECT log_id,username,password,is_verified FROM login WHERE username = ?"

	err = db.DB.QueryRow(query, req.Username).Scan(&userID, &username, &dbPassword, &isVerified)

	if err != nil {

		if err == sql.ErrNoRows {
			helpers.SendUnauthorized(w, "invalid username or password", nil)
			return
		}
		helpers.SendInternalError(w, "failed to login", err)
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(dbPassword), []byte(req.Password))

	if err != nil {

		helpers.SendUnauthorized(w, "invalid username or password", nil)
		return
	}

	if isVerified != 1{
		helpers.SendUnauthorized(w, "account not verified, please verify your account", nil)
		return
	}
	
	// generate acc token
	accessToken := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		jwt.MapClaims{
			"user_id": userID,
			"username": username,
			"exp": time.Now().Add(time.Minute * 15).Unix(),
		},
	)

	// sign token
	accessTokenString, err := accessToken.SignedString(
		[]byte(os.Getenv("JWT_SECRET")),
	)

	if err != nil {

		helpers.SendInternalError(
			w,
			"failed to generate token",
			err,
		)
		return
	}

	refreshToken := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		jwt.MapClaims{
			"user_id": userID,
			"username": username,
			"exp": time.Now().Add(time.Hour * 24 * 7).Unix(),
		},
	)
		
	refreshTokenString,err := refreshToken.SignedString(
		[]byte(os.Getenv("JWT_REFRESH_SECRET")),
	)

	if err != nil {

		helpers.SendInternalError(
			w,
			"failed to generate refresh token",
			err,
		)
		return
	}

	sessionQuery := "INSERT INTO sessions (log_id, ref_token, created_at) VALUES (?, ?, ?)"

	_, err = db.DB.Exec(sessionQuery, userID, refreshTokenString, time.Now())
	if err != nil {
		helpers.SendInternalError(
			w,
			"failed to create session",
			err,
		)
		return
	}

		helpers.SendOK(w, "login successful", map[string]interface{}{"username": username, "userID": userID, "acc_token": accessTokenString, "refresh_token": refreshTokenString})
}





func RefreshToken(w http.ResponseWriter, r *http.Request){

	w.Header().Set("Content-Type", "application/json")

	type Request struct {
		RefreshToken string `json:"refresh_token"`
	}

	var req Request
	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil{
		helpers.SendBadRequest(
			w, "invalid request body", err,
		)

		return
	}

	if req.RefreshToken == ""{
		helpers.SendBadRequest(
			w, "refresh token is required", nil,
		)

		return
	}

	// parse refresh token
	token, err := jwt.Parse(
		req.RefreshToken,
		func(token *jwt.Token) (interface{}, error) {

			return []byte(os.Getenv("JWT_REFRESH_SECRET")), nil
		},
	)

	if err != nil || !token.Valid {
		helpers.SendUnauthorized(
			w, "invalid refresh token", err,
		)
		return
	}

	var sessionID int

	query := "SELECT session_id FROM sessions WHERE ref_token = ? LIMIT 1"
	err = db.DB.QueryRow(query, req.RefreshToken).Scan(&sessionID)

	if err != nil {

		if err == sql.ErrNoRows{

			helpers.SendUnauthorized(
				w,"refresh token not found or logged out",nil,
			)
			return
		}
		helpers.SendInternalError(
			w, "failed to verify refresh token", err,
		)
		return
	}

	// extract claims
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		helpers.SendInternalError(
			w, "failed to extract claims", nil,
		)
		return
	}

	// generate NEW access token
	newAccessToken := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		jwt.MapClaims{
			"user_id": claims["user_id"],
			"username": claims["username"],
			"exp": time.Now().Add(time.Minute * 15).Unix(),
		},
	)

	accessTokenString,err := newAccessToken.SignedString(
		[]byte(os.Getenv("JWT_SECRET")),
	)

	if err != nil {
		helpers.SendInternalError(
			w,
			"failed to generate access token",
			err,
		)
		return
	}

	helpers.SendOK(w, "new access token generated successfully", map[string]interface{}{"acc_token": accessTokenString})
}


func Logout(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	type Request struct {
		RefreshToken string `json:"refresh_token"`
	}

	var req Request

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {

		helpers.SendBadRequest(
			w,
			"invalid request body",
			err,
		)
		return
	}

	if req.RefreshToken == "" {

		helpers.SendBadRequest(
			w,
			"refresh token is required",
			nil,
		)
		return
	}

	// delete refresh token from sessions table
	query := `
		DELETE FROM sessions
		WHERE ref_token = ?
	`

	result, err := db.DB.Exec(query, req.RefreshToken)

	if err != nil {

		helpers.SendInternalError(
			w,
			"failed to logout",
			err,
		)
		return
	}

	rowsAffected, _ := result.RowsAffected()

	if rowsAffected == 0 {

		helpers.SendUnauthorized(
			w,
			"invalid refresh token",
			nil,
		)
		return
	}

	helpers.SendOK(
		w,
		"logout successful",
		nil,
	)
}