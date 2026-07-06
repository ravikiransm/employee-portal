package models

import "time"

type Role string

const (
	RoleEmployee      Role = "employee"
	RoleManager       Role = "manager"
	RoleHR            Role = "hr"
	RoleAdministrator Role = "administrator"
)

// roleLevel assigns a numeric privilege level to each role.
// Higher number = broader access.
var roleLevel = map[Role]int{
	RoleEmployee:      1,
	RoleManager:       2,
	RoleHR:            3,
	RoleAdministrator: 4,
}

// IsValid reports whether r is one of the four defined roles.
func (r Role) IsValid() bool {
	_, ok := roleLevel[r]
	return ok
}

// AtLeast reports whether r has at least the privilege level of min.
func (r Role) AtLeast(min Role) bool {
	return roleLevel[r] >= roleLevel[min]
}

type User struct {
	ID             uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Email          string    `gorm:"uniqueIndex;not null"     json:"email"`
	HashedPassword string    `gorm:"not null"                 json:"-"`
	Role           Role      `gorm:"not null;default:employee" json:"role"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (User) TableName() string { return "users" }
