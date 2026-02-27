package model

// UserRole defines the access level of a user
type UserRole string

const (
	RoleNurse  UserRole = "nurse"
	RoleDoctor UserRole = "doctor"
	RoleAdmin  UserRole = "admin"
)

// User represents an authenticated hospital staff member
type User struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	Email string   `json:"email"`
	Role  UserRole `json:"role"`
}
