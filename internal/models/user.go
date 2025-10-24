package models

import "time"

// User represents a user stored in DB
type User struct {
    ID   int64     `json:"id" db:"id"`
    Name string    `json:"name" db:"name"`
    DOB  time.Time `json:"dob" db:"dob"`
}

// UserResponse is what we return to clients; Age is computed dynamically
type UserResponse struct {
    ID   int64  `json:"id"`
    Name string `json:"name"`
    DOB  string `json:"dob"`
    Age  int    `json:"age,omitempty"`
}
