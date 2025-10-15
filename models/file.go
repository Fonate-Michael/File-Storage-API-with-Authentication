package models

import "time"

type File struct {
	Id           string    `json:"id"`
	User_id      int       `json:"user_id"`
	Filename     string    `json:"filename"`
	Filepath     string    `json:"filepath"`
	Date_created time.Time `json:"date_created"`
}
