package service

import (
	"context"
	"errors"
	"os"
	"strings"
	"time"

	"secure-task-management/ent"
	"secure-task-management/ent/user"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmailAlreadyExists = errors.New("email already exists")
	ErrInvalidCredentials = errors.New("invalid email or password")
)

type AuthService struct {
	client *ent.Client
}

func NewAuthService(client *ent.Client) *AuthService {
	return &AuthService{client: client}
}

type RegisterInput struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type Claims struct {
	UserID int    `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

type LoginResult struct {
	Token     string
	ExpiresAt time.Time
}

func (s *AuthService) Register(
	ctx context.Context,
	input RegisterInput,
) (*ent.User, error) {

	email := strings.ToLower(strings.TrimSpace(input.Email))

	exists, err := s.client.User.Query().
		Where(user.EmailEQ(email)).
		Exist(ctx)
	if err != nil {
		return nil, err
	}

	if exists {
		return nil, ErrEmailAlreadyExists
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(input.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return nil, err
	}

	newUser, err := s.client.User.Create().
		SetName(strings.TrimSpace(input.Name)).
		SetEmail(email).
		SetPasswordHash(string(hashedPassword)).
		SetRole(user.RoleUser).
		Save(ctx)

	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, ErrEmailAlreadyExists
		}
		return nil, err
	}

	return newUser, nil
}

func (s *AuthService) Login(
	ctx context.Context,
	input LoginInput,
) (*LoginResult, error) {

	email := strings.ToLower(strings.TrimSpace(input.Email))

	foundUser, err := s.client.User.Query().
		Where(user.EmailEQ(email)).
		Only(ctx)

	if err != nil {
		return nil, ErrInvalidCredentials
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(foundUser.PasswordHash),
		[]byte(input.Password),
	)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		return nil, errors.New("JWT_SECRET is not configured")
	}

	expiresAt := time.Now().Add(24 * time.Hour)

	claims := Claims{
		UserID: foundUser.ID,
		Role:   string(foundUser.Role),
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "user",
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte(secret))
	if err != nil {
		return nil, err
	}

	return &LoginResult{
		Token:     signedToken,
		ExpiresAt: expiresAt,
	}, nil
}
