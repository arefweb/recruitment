package models

import "time"

type Tabler interface {
	TableName() string
}

type Job struct {
	JobID       *int       `gorm:"primaryKey;column:job_id" json:"id,omitempty"`
	Title       string     `gorm:"column:title" json:"title"`
	Location    string     `gorm:"column:location" json:"location"`
	Description string     `gorm:"column:description" json:"description"`
	CreatedAt   *time.Time `gorm:"column:created_at" json:"created_at,omitempty"`
}

type Employer struct {
	EmployerID  *int       `gorm:"primaryKey;column:employer_id" json:"id,omitempty"`
	Name        string     `gorm:"column:name" json:"name"`
	Size        int        `gorm:"column:size" json:"size"`
	Description string     `gorm:"column:description" json:"description"`
	Email       string     `gorm:"column:email" json:"email"`
	Password    string     `gorm:"column:password" json:"password"`
	CreatedAt   *time.Time `gorm:"column:created_at" json:"created_at"`
	LastLogin   *time.Time `gorm:"column:last_login" json:"last_login"`
}

type Tag struct {
	TagID int    `gorm:"primaryKey;column:tag_id" json:"id"`
	Name  string `gorm:"column:name" json:"name"`
}

type JobTag struct {
	TagID int `gorm:"primarykey;foreignKey;column:tag_id"`
	JobID int `gorm:"primarykey;foreignKey;column:job_id"`
}

func (JobTag) TableName() string {
	return "job_tag"
}

type Msg struct {
	Message string `json:"message"`
}
