package dto

// ─── Auth Request DTOs ────────────────────────────────────────────────────────

// RegisterRequest is the payload for POST /auth/register.
//
// Go concept: Struct tags with `validate:"..."` are read by
// go-playground/validator at runtime. This is similar to Laravel's
// FormRequest rules() method or Express's Joi/Zod schema.
//
// Common validators:
//   required       → field must be present and non-zero
//   email          → must be a valid email format
//   min=8          → minimum length 8 (for strings)
//   oneof=a b c    → must be one of the listed values
type RegisterRequest struct {
	Name     string `json:"name" validate:"required,min=2,max=100"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=72"`
}

// LoginRequest is the payload for POST /auth/login.
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// ─── Auth Response DTOs ───────────────────────────────────────────────────────

// UserResponse is the safe representation of a User sent to clients.
// It deliberately excludes sensitive fields like Password.
//
// Why a separate DTO instead of using the model directly?
// Even with `json:"-"` on Password in the model, using a dedicated response
// struct makes the contract explicit and prevents accidentally adding
// a new field to the model that leaks into responses.
//
// Laravel equivalent: UserResource (API Resource class).
type UserResponse struct {
	ID        uint   `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	CreatedAt string `json:"created_at"`
}

// LoginResponse is returned after a successful login.
// It includes the JWT access token and basic user info.
type LoginResponse struct {
	Token string       `json:"token"`
	User  UserResponse `json:"user"`
}
