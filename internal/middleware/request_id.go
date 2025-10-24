package middleware

import (
    "github.com/gofiber/fiber/v2"
    "github.com/google/uuid"
)

// RequestID generates or extracts request ID and adds it to response headers
func RequestID() fiber.Handler {
    return func(c *fiber.Ctx) error {
        // check if request already has an ID
        rid := c.Get("X-Request-ID")
        if rid == "" {
            // generate new UUID
            rid = uuid.New().String()
        }
        
        // store in context for logging
        c.Locals("requestId", rid)
        
        // add to response header
        c.Set("X-Request-ID", rid)
        
        return c.Next()
    }
}
