package service

import (
    "time"

    "ainyx/db/sqlc"
    "ainyx/internal/models"
)

// UserService handles business logic for users
type UserService struct {
    store *sqlc.Store
}

func NewUserService(store *sqlc.Store) *UserService {
    return &UserService{store: store}
}

// CreateUser creates a user and returns created model
func (s *UserService) CreateUser(name string, dob time.Time) (*models.User, error) {
    id, err := s.store.CreateUser(name, dob)
    if err != nil {
        return nil, err
    }
    
    return &models.User{
        ID:   id,
        Name: name,
        DOB:  dob,
    }, nil
}

func (s *UserService) GetUser(id int64) (*models.User, error) {
    uid, name, dob, err := s.store.GetUser(id)
    if err != nil {
        return nil, err
    }
    return &models.User{ID: uid, Name: name, DOB: dob}, nil
}

func (s *UserService) UpdateUser(id int64, name string, dob time.Time) (*models.User, error) {
    if err := s.store.UpdateUser(id, name, dob); err != nil {
        return nil, err
    }
    return &models.User{ID: id, Name: name, DOB: dob}, nil
}

func (s *UserService) DeleteUser(id int64) error {
    return s.store.DeleteUser(id)
}

func (s *UserService) ListUsers() ([]models.User, error) {
    rows, err := s.store.ListUsers()
    if err != nil {
        return nil, err
    }
    out := make([]models.User, 0, len(rows))
    for _, r := range rows {
        out = append(out, models.User{ID: r.ID, Name: r.Name, DOB: r.DOB})
    }
    return out, nil
}

// ListUsersWithPagination returns paginated users
func (s *UserService) ListUsersWithPagination(limit, offset int) ([]models.User, int, error) {
    // get total count
    total, err := s.store.CountUsers()
    if err != nil {
        return nil, 0, err
    }
    
    rows, err := s.store.ListUsersWithPagination(limit, offset)
    if err != nil {
        return nil, 0, err
    }
    
    out := make([]models.User, 0, len(rows))
    for _, r := range rows {
        out = append(out, models.User{ID: r.ID, Name: r.Name, DOB: r.DOB})
    }
    return out, total, nil
}

// CalculateAge computes age in years from dob using time.Now()
func CalculateAge(dob time.Time) int {
    now := time.Now()
    years := now.Year() - dob.Year()
    
    // check if birthday hasn't happened yet this year
    if now.Month() < dob.Month() || (now.Month() == dob.Month() && now.Day() < dob.Day()) {
        years--
    }
    return years
}
