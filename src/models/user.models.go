package models

import mongodb "go-mvc/src/repository/mongo"

type User struct {
	mongodb.BaseCollection `bson:",inline"`
	Username               string `json:"username" bson:"username"`
	Fullname               string `json:"fullname" bson:"fullname"`
	Firstname              string `json:"firstname" bson:"firstname"`
	Lastname               string `json:"lastname" bson:"lastname"`
	Phone                  string `json:"phone" bson:"phone"`
	Email                  string `json:"email" bson:"email"`
	Password               string `json:"password" bson:"password"`
}
