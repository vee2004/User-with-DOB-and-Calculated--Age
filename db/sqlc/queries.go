package sqlc

import (
    "database/sql"
    "time"
)

// Store wraps DB connection for CRUD operations
type Store struct {
    db *sql.DB
}

func New(db *sql.DB) *Store {
    return &Store{db: db}
}

// CreateUser inserts a user and returns the new ID
func (s *Store) CreateUser(name string, dob time.Time) (int64, error) {
    res, err := s.db.Exec("INSERT INTO users (name, dob) VALUES (?, ?)", name, dob)
    if err != nil {
        return 0, err
    }
    return res.LastInsertId()
}

// GetUser fetches a single user by id
func (s *Store) GetUser(id int64) (int64, string, time.Time, error) {
    var uid int64
    var name string
    var dob time.Time
    row := s.db.QueryRow("SELECT id, name, dob FROM users WHERE id = ?", id)
    if err := row.Scan(&uid, &name, &dob); err != nil {
        return 0, "", time.Time{}, err
    }
    return uid, name, dob, nil
}

// UpdateUser updates a user's name and dob
func (s *Store) UpdateUser(id int64, name string, dob time.Time) error {
    _, err := s.db.Exec("UPDATE users SET name = ?, dob = ? WHERE id = ?", name, dob, id)
    return err
}

// DeleteUser deletes a user by id
func (s *Store) DeleteUser(id int64) error {
    _, err := s.db.Exec("DELETE FROM users WHERE id = ?", id)
    return err
}

// ListUsers returns all users
func (s *Store) ListUsers() ([]struct{
    ID int64
    Name string
    DOB time.Time
}, error) {
    rows, err := s.db.Query("SELECT id, name, dob FROM users ORDER BY id")
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    var out []struct{
        ID int64
        Name string
        DOB time.Time
    }
    for rows.Next() {
        var u struct{
            ID int64
            Name string
            DOB time.Time
        }
        if err := rows.Scan(&u.ID, &u.Name, &u.DOB); err != nil {
            return nil, err
        }
        out = append(out, u)
    }
    return out, nil
}

// ListUsersWithPagination returns users with limit and offset
func (s *Store) ListUsersWithPagination(limit, offset int) ([]struct{
    ID int64
    Name string
    DOB time.Time
}, error) {
    rows, err := s.db.Query("SELECT id, name, dob FROM users ORDER BY id LIMIT ? OFFSET ?", limit, offset)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    var out []struct{
        ID int64
        Name string
        DOB time.Time
    }
    for rows.Next() {
        var u struct{
            ID int64
            Name string
            DOB time.Time
        }
        if err := rows.Scan(&u.ID, &u.Name, &u.DOB); err != nil {
            return nil, err
        }
        out = append(out, u)
    }
    return out, nil
}

// CountUsers returns total user count
func (s *Store) CountUsers() (int, error) {
    var count int
    err := s.db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
    return count, err
}
