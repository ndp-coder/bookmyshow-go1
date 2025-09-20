package controllers

import (
	"bookmyshow/database"
	"bookmyshow/midlewares"
	"bookmyshow/models"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func AdminSigup(c *gin.Context) {

	var userInput struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&userInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid input",
			"error":   err.Error(),
		})
		return
	}

	user := models.User{
		Email:    userInput.Email,
		Password: userInput.Password,
	}

	res := database.DB.Exec("INSERT INTO admin (email, password) VALUES (?, ?)", user.Email, user.Password)

	if res.Error != nil {
		fmt.Println("Error inserting user:", res.Error)
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Signup failed",
		})
		return
	}

	token, err := midlewares.GenerateToken(user.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Could not generate token",
			"error":   err.Error(),
		})
		return
	}

	res_2 := database.DB.Exec("UPDATE admin SET token = ? WHERE email = ?", token, user.Email)

	if res_2.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Could not save token",
		})
		return
	}

	fmt.Println("User signed up:", user.Email)
	c.JSON(http.StatusOK, gin.H{
		"message": "Signup successful",
		"user":    user.Email,
	})
}

func AdminVerifyPassword(inputPassword, storedPassword string) bool {
	return inputPassword == storedPassword
}

func AdminLogin(c *gin.Context) {
	var userInput struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&userInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid input",
			"error":   err.Error(),
		})
		return
	}
	pass_from_db := ""
	err := database.DB.Raw("SELECT password FROM admin WHERE email = ?", userInput.Email).Scan(&pass_from_db).Error
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "Login failed",
		})
		return
	}

	var token string
	res_3 := database.DB.Raw("SELECT token FROM admin WHERE email = ?", userInput.Email).Scan(&token)
	if res_3.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Could not fetch token",
			"error":   res_3.Error,
		})
		return
	}

	fmt.Println(token)

	if AdminVerifyPassword(userInput.Password, pass_from_db) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Login successful",
			"user":    userInput.Email,

			"token": token,
		})
		return
	}

	c.JSON(http.StatusUnauthorized, gin.H{
		"message": "Login failed",
	})
}

func AddTheater(c *gin.Context) {

	token := c.GetString("token")
	email := c.GetString("email")

	var userInput struct {
		Name        string `json:"name"`
		Location    string `json:"location"`
		No_of_halls int    `json:"no_of_halls"`
	}

	if err := c.ShouldBindJSON(&userInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid input",
		})
		return
	}

	var token_from_db string

	res := database.DB.Raw("select token from admin where email = ?", email).Scan(&token_from_db).Error

	if res != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "cant fetch token",
		})
		return
	}

	if token_from_db != token {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "you are not allowed to do this operations",
		})
		return
	}

	var isTheaterExist string

	res_2 := database.DB.Raw("select name from theaters where name = ?", userInput.Name).Scan(&isTheaterExist).Error

	if res_2 != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "db error",
		})
		return
	}

	if isTheaterExist != "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Theater already present",
		})
		return
	}

	uuid_theater := uuid.New()

	res_1 := database.DB.Exec("insert into theaters ( name , location , no_of_halls , id) values (?,? , ? , ?)", userInput.Name, userInput.Location, userInput.No_of_halls, uuid_theater.String())

	if res_1.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "cant add details into database",
		})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"Token": token,
		"email": email,
	})

}

func AddHall(c *gin.Context) {

	// token := c.GetString("token")
	email := c.GetString("email")

	var userInput struct {
		Hall_no      int    `json:"hall_no"`
		Theater_name string `json:"theater_name"`
		No_of_seats  int    `json:"no_of_seats"`
	}

	if err := c.ShouldBindJSON(&userInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid Input",
		})
		return
	}
	var isEmailValid string
	res := database.DB.Raw("select email from admin where email = ?", email).Scan(&isEmailValid).Error

	if res != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "data base error....",
		})
		return
	}

	if isEmailValid == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "you are not allowed to this functions",
		})
		return
	}
	var isTheaterExist string
	res_1 := database.DB.Raw("select name from theaters where name = ?", userInput.Theater_name).Scan(&isTheaterExist).Error

	if res_1 != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "data base error",
		})
		return
	}

	if isTheaterExist == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "there is no such theater please add theater first",
		})
		return
	}

	var isHallExist int
	res_2 := database.DB.Raw("select hall_no from halls where (theater_name,hall_no )= (?,?)", userInput.Theater_name, userInput.Hall_no).Scan(&isHallExist).Error

	if res_2 != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "data base error..",
		})
		return
	}

	if isHallExist != 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "this hall is alredy exist please change the hall number",
		})
		return
	}

	res_3 := database.DB.Exec("insert into halls (hall_no , theater_name , no_of_seats) values (? , ? , ?)", userInput.Hall_no, userInput.Theater_name, userInput.No_of_seats)

	if res_3.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "error in adding data into database",
		})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"message": "hall is added}",
	})

}

func AddMovie(c *gin.Context) {

	email := c.GetString("email")

	var userInput struct {
		Movie_name string `json:"movie_name"`
		Location   string `json:"location"`
	}

	if err := c.ShouldBindJSON(&userInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid Input",
		})
		return
	}
	var isEmailValid string
	res := database.DB.Raw("select email from admin where email = ?", email).Scan(&isEmailValid).Error

	if res != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "data base error....",
		})
		return
	}

	if isEmailValid == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "you are not allowed to this functions",
		})
		return
	}

	var isMovieValid string

	res_1 := database.DB.Raw("select movie_name from movies where movie_name = ?", userInput.Movie_name).Scan(&isMovieValid).Error

	if res_1 != nil {
		c.JSON(400, gin.H{
			"message": "database error",
		})
		return
	}

	if isMovieValid != "" {
		c.JSON(400, gin.H{
			"message": "movie already exists",
		})
		return
	}

	uuid_movie := uuid.New()

	res_2 := database.DB.Exec("insert into movies (movie_name , location , id) values (? , ? , ?)", userInput.Movie_name, userInput.Location, uuid_movie.String())

	if res_2.Error != nil {
		c.JSON(400, gin.H{
			"message": "internal server error",
		})
		return
	}

	c.JSON(200, gin.H{
		"message": "movie added successfully",
	})

}

func AddMovieInTheater(c *gin.Context) {
	email := c.GetString("email")

	var userInput struct {
		Theater_name string `json:"theater_name"`
		Movie_name   string `json:"movie_name"`
	}

	if err := c.ShouldBindJSON(&userInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid Input",
		})
		return
	}
	var isEmailValid string
	res := database.DB.Raw("select email from admin where email = ?", email).Scan(&isEmailValid).Error

	if res != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "data base error....",
		})
		return
	}

	if isEmailValid == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "you are not allowed to this functions",
		})
		return
	}

	var isTheaterExist string
	res_1 := database.DB.Raw("select name from theaters where name = ?", userInput.Theater_name).Scan(&isTheaterExist).Error

	if res_1 != nil {
		c.JSON(400, gin.H{
			"message": "data base error",
		})
		return
	}
	if isTheaterExist == "" {
		c.JSON(400, gin.H{
			"message": "there is no such theater",
		})
		return
	}

	var isMovieExist string
	res_2 := database.DB.Raw("select movie_name from movies where movie_name = ?", userInput.Movie_name).Scan(&isMovieExist).Error

	if res_2 != nil {
		c.JSON(400, gin.H{
			"message": "data base error",
		})
		return
	}
	if isMovieExist == "" {
		c.JSON(400, gin.H{
			"message": "there is no such Movie",
		})
		return
	}

	res_3 := database.DB.Exec("insert into movie_theater (movie_name , theater_name) values (?,?)", userInput.Movie_name, userInput.Theater_name)

	if res_3 != nil {
		c.JSON(400, gin.H{
			"message": "data base error",
		})
		return
	}

	c.JSON(200, gin.H{
		"message": "success",
	})
}

func DeleteTheater(c *gin.Context) {

	email := c.GetString("email")

	var userInput struct {
		Theater_name string `json:"theater_name"`
	}

	if err := c.ShouldBindJSON(&userInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid Input",
		})
		return
	}
	var isEmailValid string
	res := database.DB.Raw("select email from admin where email = ?", email).Scan(&isEmailValid).Error

	if res != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "data base error....",
		})
		return
	}

	if isEmailValid == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "you are not allowed to this functions",
		})
		return
	}

	var isTheaterExist string
	res_1 := database.DB.Raw("select name from theaters where name = ?", userInput.Theater_name).Scan(&isTheaterExist).Error

	if res_1 != nil {
		c.JSON(400, gin.H{
			"message": "data base error",
		})
		return
	}
	if isTheaterExist == "" {
		c.JSON(400, gin.H{
			"message": "there is no such theater",
		})
		return
	}
	res_2 := database.DB.Exec("delete from theaters where name = ?", userInput.Theater_name)

	if res_2.Error != nil {
		c.JSON(400, gin.H{
			"message": "database error",
		})
		return
	}

	c.JSON(200, gin.H{
		"message": "success",
	})

}

func DeleteHall(c *gin.Context) {

	email := c.GetString("email")

	var userInput struct {
		Theater_name string `json:"theater_name"`
		Hall_no      int    `json:"hall_no"`
	}

	if err := c.ShouldBindJSON(&userInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid Input",
		})
		return
	}
	var isEmailValid string
	res := database.DB.Raw("select email from admin where email = ?", email).Scan(&isEmailValid).Error

	if res != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "data base error....",
		})
		return
	}

	if isEmailValid == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "you are not allowed to this functions",
		})
		return
	}

	var isTheaterExist string
	res_1 := database.DB.Raw("select name from theaters where name = ?", userInput.Theater_name).Scan(&isTheaterExist).Error

	if res_1 != nil {
		c.JSON(400, gin.H{
			"message": "data base error",
		})
		return
	}
	if isTheaterExist == "" {
		c.JSON(400, gin.H{
			"message": "there is no such theater",
		})
		return
	}

	var isHallExist string
	res_2 := database.DB.Raw("select hall_no from halls where hall_no = ?", userInput.Theater_name).Scan(&isHallExist).Error

	if res_2 != nil {
		c.JSON(400, gin.H{
			"message": "data base error",
		})
		return
	}
	if isHallExist == "" {
		c.JSON(400, gin.H{
			"message": "there is no such hall",
		})
		return
	}

	res_3 := database.DB.Exec("delete from halls where hall_no = ? and theater_name = ?", userInput.Hall_no, userInput.Theater_name)

	if res_3.Error != nil {
		c.JSON(400, gin.H{
			"message": "database error",
		})
		return
	}

	c.JSON(200, gin.H{
		"message": "success",
	})

}

func DeleteMovie(c *gin.Context) {

	email := c.GetString("email")

	var userInput struct {
		Movie_name string `json:"movie_name"`
	}

	if err := c.ShouldBindJSON(&userInput); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid Input",
		})
		return
	}
	var isEmailValid string
	res := database.DB.Raw("select email from admin where email = ?", email).Scan(&isEmailValid).Error

	if res != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "data base error....",
		})
		return
	}

	if isEmailValid == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "you are not allowed to this functions",
		})
		return
	}

	var isMovieExist string
	res_1 := database.DB.Raw("select movie_name from movies where movie_name = ?", userInput.Movie_name).Scan(&isMovieExist).Error

	if res_1 != nil {
		c.JSON(400, gin.H{
			"message": "data base error",
		})
		return
	}
	if isMovieExist == "" {
		c.JSON(400, gin.H{
			"message": "there is no such Movie",
		})
		return
	}
	res_2 := database.DB.Exec("delete from movies where movie_name = ?", userInput.Movie_name)

	if res_2.Error != nil {
		c.JSON(400, gin.H{
			"message": "database error",
		})
		return
	}

	res_3 := database.DB.Exec("delete from movie_theater where movie_name = ?", userInput.Movie_name)

	if res_3.Error != nil {
		c.JSON(400, gin.H{
			"message": "database error",
		})
	}

	c.JSON(200, gin.H{
		"message": "success",
	})
}
