package models

type Theaters struct {
	name        string `json:"id" db:"name"`
	location    string `json:"id" db:"location"`
	no_of_halls int    `json:"id" db:"no_of_halls"`
}

type Movies struct {
	id         string `json:"id" db:"id"`
	movie_name string `json:"id" db:"movie_name"`
}

type Halls struct {
	hall_no      int    `json:"id" db:"hall_no"`
	theater_name string `json:"id" db:"theater_name"`
	no_of_seats  int    `json:"id" db:"no_of_seats"`
}

type User struct {
	Email    string `json:"id" db:"email"`
	Password string `json:"id" db:"password"`
	token    string `json:"id" db:"token"`
}

type Admin struct {
	Email    string `json:"id" db:"email"`
	Password string `json:"id" db:"password"`
	token    string `json:"id" db:"token"`
}
