package models

import "time"

type Role string

const (
	RoleEmployee      Role = "employee"
	RoleManager       Role = "manager"
	RoleHR            Role = "hr"
	RoleAdministrator Role = "administrator"
)

type User struct {
	ID             uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Email          string    `gorm:"uniqueIndex;not null"     json:"email"`
	HashedPassword string    `gorm:"not null"                 json:"-"`
	Role           Role      `gorm:"not null;default:employee" json:"role"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (User) TableName() string { return "users" }
