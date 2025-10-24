package handler

import (
    "strconv"
    "time"

    "github.com/go-playground/validator/v10"
    "github.com/gofiber/fiber/v2"
    "go.uber.org/zap"

    "ainyx/internal/models"
    "ainyx/internal/service"
)

type CreateUserRequest struct {
    Name string `json:"name" validate:"required,min=1"`
    DOB  string `json:"dob" validate:"required,datetime=2006-01-02"`
}

type UpdateUserRequest struct {
    Name string `json:"name" validate:"required,min=1"`
    DOB  string `json:"dob" validate:"required,datetime=2006-01-02"`
}

type UserHandler struct {
    svc *service.UserService
    vld *validator.Validate
    lg  *zap.Logger
}

func NewUserHandler(svc *service.UserService, lg *zap.Logger) *UserHandler {
    return &UserHandler{svc: svc, vld: validator.New(), lg: lg}
}

func (h *UserHandler) Create(c *fiber.Ctx) error {
    var req CreateUserRequest
    if err := c.BodyParser(&req); err != nil {
        h.lg.Sugar().Warnw("invalid body", "err", err)
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid request body"})
    }
    
    if err := h.vld.Struct(&req); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
    }
    
    dob, err := time.Parse("2006-01-02", req.DOB)
    if err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "dob must be in YYYY-MM-DD"})
    }
    
    u, err := h.svc.CreateUser(req.Name, dob)
    if err != nil {
        h.lg.Sugar().Errorw("create user failed", "err", err)
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal"})
    }
    
    return c.Status(fiber.StatusCreated).JSON(fiber.Map{
        "id":   u.ID,
        "name": u.Name,
        "dob":  u.DOB.Format("2006-01-02"),
    })
}

func (h *UserHandler) Get(c *fiber.Ctx) error {
    idStr := c.Params("id")
    id, err := strconv.ParseInt(idStr, 10, 64)
    if err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
    }
    
    u, err := h.svc.GetUser(id)
    if err != nil {
        return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "not found"})
    }
    
    age := service.CalculateAge(u.DOB)
    resp := models.UserResponse{
        ID:   u.ID,
        Name: u.Name,
        DOB:  u.DOB.Format("2006-01-02"),
        Age:  age,
    }
    return c.JSON(resp)
}

func (h *UserHandler) Update(c *fiber.Ctx) error {
    idStr := c.Params("id")
    id, err := strconv.ParseInt(idStr, 10, 64)
    if err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
    }
    
    var req UpdateUserRequest
    if err := c.BodyParser(&req); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
    }
    
    if err := h.vld.Struct(&req); err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
    }
    
    dob, err := time.Parse("2006-01-02", req.DOB)
    if err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "dob must be in YYYY-MM-DD"})
    }
    
    u, err := h.svc.UpdateUser(id, req.Name, dob)
    if err != nil {
        h.lg.Sugar().Errorw("update failed", "err", err)
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal"})
    }
    
    return c.JSON(fiber.Map{
        "id":   u.ID,
        "name": u.Name,
        "dob":  u.DOB.Format("2006-01-02"),
    })
}

func (h *UserHandler) Delete(c *fiber.Ctx) error {
    idStr := c.Params("id")
    id, err := strconv.ParseInt(idStr, 10, 64)
    if err != nil {
        return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
    }
    if err := h.svc.DeleteUser(id); err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal"})
    }
    return c.SendStatus(fiber.StatusNoContent)
}

func (h *UserHandler) List(c *fiber.Ctx) error {
    // check for pagination params
    limitStr := c.Query("limit")
    offsetStr := c.Query("offset")
    
    // if no pagination params, return all users
    if limitStr == "" && offsetStr == "" {
        users, err := h.svc.ListUsers()
        if err != nil {
            return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal"})
        }
        out := make([]models.UserResponse, 0, len(users))
        for _, u := range users {
            age := service.CalculateAge(u.DOB)
            out = append(out, models.UserResponse{ID: u.ID, Name: u.Name, DOB: u.DOB.Format("2006-01-02"), Age: age})
        }
        return c.JSON(out)
    }
    
    // parse pagination params
    limit := 10 // default
    if limitStr != "" {
        if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
            limit = l
        }
    }
    
    offset := 0
    if offsetStr != "" {
        if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
            offset = o
        }
    }
    
    users, total, err := h.svc.ListUsersWithPagination(limit, offset)
    if err != nil {
        return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal"})
    }
    
    out := make([]models.UserResponse, 0, len(users))
    for _, u := range users {
        age := service.CalculateAge(u.DOB)
        out = append(out, models.UserResponse{ID: u.ID, Name: u.Name, DOB: u.DOB.Format("2006-01-02"), Age: age})
    }
    
    return c.JSON(fiber.Map{
        "data":   out,
        "total":  total,
        "limit":  limit,
        "offset": offset,
    })
}
