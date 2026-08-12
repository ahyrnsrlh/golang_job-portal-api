package service

import (
	"errors"
	"fmt"
	"time"

	"job-application-api/config"
	"job-application-api/internal/dto"
	"job-application-api/internal/model"
	"job-application-api/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// ─── Sentinel Errors ──────────────────────────────────────────────────────────
//
// Go concept: Sentinel errors are package-level error variables used as
// unique identifiers for specific error conditions.
//
// The service layer returns these typed errors. The handler layer checks
// them with errors.Is() and maps them to the correct HTTP status codes.
//
// This is Go's equivalent of throwing custom Exception classes in PHP:
//   throw new EmailAlreadyTakenException();  // PHP
//   return ErrEmailAlreadyTaken              // Go
//
// Why not return HTTP status codes from the service?
// The service must not know about HTTP. If you later call the service from
// a CLI command or a gRPC handler, HTTP codes would be meaningless.
var (
	ErrEmailAlreadyTaken = errors.New("email is already taken")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUserNotFound       = errors.New("user not found")
)

// AuthService defines the contract for authentication business logic.
type AuthService interface {
	Register(req *dto.RegisterRequest) (*dto.UserResponse, error)
	Login(req *dto.LoginRequest) (*dto.LoginResponse, error)
	GetCurrentUser(userID uint) (*dto.UserResponse, error)
}

// authService is the concrete implementation.
// It depends on UserRepository (interface) and AppConfig.
type authService struct {
	userRepo repository.UserRepository
	cfg      *config.AppConfig
}

// NewAuthService creates a new authService via constructor injection.
// The caller (main.go or routes.go) provides all dependencies.
func NewAuthService(userRepo repository.UserRepository, cfg *config.AppConfig) AuthService {
	return &authService{
		userRepo: userRepo,
		cfg:      cfg,
	}
}

// Register creates a new user account.
//
// Business rules enforced here:
//   1. Email must not already exist
//   2. Password must be hashed before storage (NEVER store plain text)
func (s *authService) Register(req *dto.RegisterRequest) (*dto.UserResponse, error) {
	// 1. Check if email is already taken
	exists, err := s.userRepo.EmailExists(req.Email)
	if err != nil {
		return nil, fmt.Errorf("checking email existence: %w", err)
	}
	if exists {
		return nil, ErrEmailAlreadyTaken
	}

	// 2. Hash the password using bcrypt.
	//
	// Go concept: bcrypt.GenerateFromPassword() is Go's equivalent of
	// PHP's password_hash() or bcrypt() in Node.js.
	//
	// Cost factor 12 is a good production default:
	//   - Too low (< 10): fast to crack by brute force
	//   - Too high (> 14): too slow, impacts registration UX
	//   - 12: ~250ms per hash, balanced for security and UX
	//
	// bcrypt max input length is 72 bytes — enforce in validation (max=72).
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		return nil, fmt.Errorf("hashing password: %w", err)
	}

	// 3. Create the user model
	user := &model.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: string(hashedPassword),
		Role:     model.RoleUser, // new users are always "user", never "admin"
	}

	// 4. Persist to database
	if err := s.userRepo.Create(user); err != nil {
		return nil, fmt.Errorf("creating user: %w", err)
	}

	return toUserResponse(user), nil
}

// Login authenticates a user and returns a JWT token on success.
//
// Security note: We return the same generic error message for both
// "email not found" and "wrong password". This prevents user enumeration
// attacks where an attacker probes which emails are registered.
func (s *authService) Login(req *dto.LoginRequest) (*dto.LoginResponse, error) {
	// 1. Find user by email
	user, err := s.userRepo.FindByEmail(req.Email)
	if err != nil {
		return nil, fmt.Errorf("finding user: %w", err)
	}
	if user == nil {
		// User not found — return generic error (don't reveal "email not registered")
		return nil, ErrInvalidCredentials
	}

	// 2. Compare the submitted password with the stored hash.
	//
	// bcrypt.CompareHashAndPassword() returns nil if they match, or an error
	// if they don't. Equivalent to PHP's password_verify() or bcrypt.compare()
	// in Node.js. It handles the salt internally — bcrypt embeds the salt
	// inside the hash string.
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	// 3. Generate JWT token
	token, err := s.generateJWT(user)
	if err != nil {
		return nil, fmt.Errorf("generating token: %w", err)
	}

	return &dto.LoginResponse{
		Token: token,
		User:  *toUserResponse(user),
	}, nil
}

// GetCurrentUser retrieves the authenticated user's profile.
func (s *authService) GetCurrentUser(userID uint) (*dto.UserResponse, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, fmt.Errorf("finding user: %w", err)
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	return toUserResponse(user), nil
}

// ─── JWT Claims ───────────────────────────────────────────────────────────────

// JWTClaims defines the payload embedded in our JWT tokens.
//
// Go concept: We embed jwt.RegisteredClaims to include standard JWT fields
// (exp, iat, iss, etc.) automatically. Then we add our custom fields.
//
// This is similar to extending a base class in PHP/JS, but using Go's
// struct embedding (composition over inheritance).
type JWTClaims struct {
	UserID uint             `json:"user_id"`
	Role   model.UserRole   `json:"role"`
	jwt.RegisteredClaims
}

// generateJWT creates and signs a JWT token for the given user.
func (s *authService) generateJWT(user *model.User) (string, error) {
	now := time.Now()
	expiresAt := now.Add(time.Duration(s.cfg.JWTExpiryHours) * time.Hour)

	claims := JWTClaims{
		UserID: user.ID,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
			Subject:   fmt.Sprintf("%d", user.ID),
		},
	}

	// Sign the token using HMAC-SHA256 (HS256).
	// The secret key comes from config (environment variable) — NEVER hardcoded.
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(s.cfg.JWTSecret))
	if err != nil {
		return "", err
	}

	return signed, nil
}

// ─── Mapper ───────────────────────────────────────────────────────────────────

// toUserResponse converts a model.User to a dto.UserResponse.
// This is Go's equivalent of a Laravel Resource transformer.
// By centralizing this mapping, all places that return user data
// are guaranteed to exclude sensitive fields.
func toUserResponse(user *model.User) *dto.UserResponse {
	return &dto.UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		Role:      string(user.Role),
		CreatedAt: user.CreatedAt.Format(time.RFC3339),
	}
}
