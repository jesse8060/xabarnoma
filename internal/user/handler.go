package user

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"

	"pingo/internal/models"
)

type Handler struct {
	repo *UserRepository
}

func NewHandler(repo *UserRepository) *Handler {
	return &Handler{repo: repo}
}

// Register creates a new user account.
//
//	@Summary		Register a new user
//	@Description	Creates a user with an email, password, first name and last name. The password is hashed before storage and never returned.
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Param			request	body		RegisterRequest		true	"Registration payload"
//	@Success		201		{object}	RegisterResponse
//	@Failure		400		{object}	ErrorResponse
//	@Failure		409		{object}	ErrorResponse
//	@Failure		500		{object}	ErrorResponse
//	@Router			/api/register [post]
func (h *Handler) Register(c *fiber.Ctx) error {
	var req RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "malformed request body"})
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if msg, ok := validateRegister(req); !ok {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: msg})
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{Error: "internal error"})
	}

	u := &models.User{
		Email:        req.Email,
		PasswordHash: string(hash),
		Firstname:    req.Firstname,
		Lastname:     req.Lastname,
	}

	if err := h.repo.Create(c.Context(), u); err != nil {
		if errors.Is(err, ErrDuplicateEmail) {
			return c.Status(fiber.StatusConflict).JSON(ErrorResponse{Error: "email already registered"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{Error: "internal error"})
	}

	return c.Status(fiber.StatusCreated).JSON(RegisterResponse{
		ID:        u.ID,
		Email:     u.Email,
		Firstname: u.Firstname,
		Lastname:  u.Lastname,
		CreatedAt: u.CreatedAt,
	})
}

func validateRegister(r RegisterRequest) (string, bool) {
	if r.Email == "" || !strings.Contains(r.Email, "@") {
		return "invalid email", false
	}
	if len(r.Password) < 8 {
		return "password must be at least 8 characters", false
	}
	if r.Firstname == "" || r.Lastname == "" {
		return "firstname and lastname are required", false
	}
	return "", true
}
