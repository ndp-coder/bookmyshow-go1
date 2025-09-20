package controllers

import (
	"bookmyshow/database"
	"bookmyshow/midlewares"
	"bookmyshow/models"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Sigup(c *gin.Context) {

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

	res := database.DB.Exec("INSERT INTO users (email, password) VALUES (?, ?)", user.Email, user.Password)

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

	res_2 := database.DB.Exec("UPDATE users SET token = ? WHERE email = ?", token, user.Email)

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

func VerifyPassword(inputPassword, storedPassword string) bool {
	return inputPassword == storedPassword
}

func Login(c *gin.Context) {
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
	err := database.DB.Raw("SELECT password FROM users WHERE email = ?", userInput.Email).Scan(&pass_from_db).Error
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"message": "Login failed",
		})
		return
	}

	var token string
	res_3 := database.DB.Raw("SELECT token FROM users WHERE email = ?", userInput.Email).Scan(&token)
	if res_3.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"message": "Could not fetch token",
			"error":   res_3.Error,
		})
		return
	}

	fmt.Println(token)

	if VerifyPassword(userInput.Password, pass_from_db) {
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

func BookSeat(c *gin.Context) {

	var userInput struct {
		Theater_name string `json:"theater_name"`
		Movie_name   string `json:"movie_name"`
		Hall_no      int    `json:"hall_no"`
	}

	var isMovieExist string
	res_1 := database.DB.Raw("select movie_name from movie_theater where movie_name = ? and theater_name = ?", userInput.Movie_name, userInput.Theater_name).Scan(&isMovieExist).Error

	if res_1 != nil {
		c.JSON(400, gin.H{
			"message": "data base error",
		})
		return
	}
	if isMovieExist == "" {
		c.JSON(400, gin.H{
			"message": "there is no such Movie in that theater",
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
	c.JSON(200, gin.H{
		"message": "ticket booked successfully",
	})

}
func GetMovies(c *gin.Context) {

	var movies []models.Movies

	res := database.DB.Find(&movies)

	if res.Error != nil {
		c.JSON(400, gin.H{
			"message": "database error",
		})
		return
	}

	c.JSON(200, gin.H{"movies": movies})

}
func GetHalls(c *gin.Context) {

	var halls []models.Movies

	res := database.DB.Find(&halls)

	if res.Error != nil {
		c.JSON(400, gin.H{
			"message": "database error",
		})
		return
	}

	c.JSON(200, gin.H{"movies": halls})

}
func GetTheaters(c *gin.Context) {

	var theaters []models.Movies

	res := database.DB.Find(&theaters)

	if res.Error != nil {
		c.JSON(400, gin.H{
			"message": "database error",
		})
		return
	}

	c.JSON(200, gin.H{"movies": theaters})

}
