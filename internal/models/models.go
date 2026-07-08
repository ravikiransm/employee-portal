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

type Employee struct {
	ID         uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID     uint      `gorm:"uniqueIndex;not null"     json:"user_id"`
	FirstName  string    `gorm:"not null;default:''"      json:"first_name"`
	LastName   string    `gorm:"not null;default:''"      json:"last_name"`
	Department string    `gorm:"not null;default:''"      json:"department"`
	JobTitle   string    `gorm:"not null;default:''"      json:"job_title"`
	Phone      string    `gorm:"not null;default:''"      json:"phone"`
	Address    string    `gorm:"not null;default:''"      json:"address"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (Employee) TableName() string { return "employees" }

type LeaveStatus string

const (
	LeaveStatusPending  LeaveStatus = "PENDING"
	LeaveStatusApproved LeaveStatus = "APPROVED"
	LeaveStatusRejected LeaveStatus = "REJECTED"
)

type LeaveRequest struct {
	ID         uint        `gorm:"primaryKey;autoIncrement"   json:"id"`
	EmployeeID uint        `gorm:"not null;index"             json:"employee_id"`
	Type       string      `gorm:"not null"                   json:"type"`
	StartDate  time.Time   `gorm:"type:date;not null"         json:"start_date"`
	EndDate    time.Time   `gorm:"type:date;not null"         json:"end_date"`
	Status     LeaveStatus `gorm:"not null;default:'PENDING'" json:"status"`
	Comments   string      `gorm:"not null;default:''"        json:"comments"`
	CreatedAt  time.Time   `json:"created_at"`
	UpdatedAt  time.Time   `json:"updated_at"`
}

func (LeaveRequest) TableName() string { return "leave_requests" }
