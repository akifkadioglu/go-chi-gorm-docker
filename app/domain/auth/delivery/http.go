package delivery

import (
	"log"
	"net/http"

	"github.com/akifkadioglu/starter/app/domain/auth/dto"
	"github.com/akifkadioglu/starter/app/domain/auth/service"
	shared_dto "github.com/akifkadioglu/starter/app/shared/dto"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
	"github.com/go-playground/validator/v10"
	"github.com/akifkadioglu/starter/app/shared"
)

var svc *service.AuthService
var validate = validator.New()

func NewHandlers() http.Handler {
	svc = service.NewService()
	r := chi.NewRouter()
	r.Post("/login", login)
	r.Post("/register", register)

	return r
}

// @Summary      Kullanıcı girişi
// @Description  Kullanıcı giriş yapar
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body dto.LoginRequest true "Login request"
// @Success      200 {object} shared_dto.Response[string]
// @Failure      400 {object} shared_dto.Response[any]
// @Failure      500 {object} shared_dto.Response[any]
// @Router       /auth/login [post]
func login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest

	if err := render.DecodeJSON(r.Body, &req); err != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, shared_dto.Response[any]{
			Success: false,
			Error:   shared.ErrBadRequest,
			Message: shared.T(r.Context(), "shared.error.decode"),
		})
		return
	}

	if err := validate.Struct(&req); err != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, shared_dto.Response[any]{
			Success: false,
			Error:   shared.ErrValidationFailed,
			Message: shared.T(r.Context(), "shared.error.validate"),
		})
		return
	}

	token, err := svc.Login(r.Context(), req)
	if err != nil {
		render.Status(r, http.StatusUnauthorized)
		render.JSON(w, r, shared_dto.Response[any]{
			Success: false,
			Error:   shared.ErrUnauthorized,
			Message: err.Error(),
		})
		return
	}

	render.JSON(w, r, shared_dto.Response[string]{
		Success: true,
		Message: shared.T(r.Context(), "auth.login.success"),
		Data:    &token,
	})
}

// @Summary      Kullanıcı kaydı
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body body dto.RegisterRequest true "Register request"
// @Success      200 {object} shared_dto.Response[string]
// @Failure      400 {object} shared_dto.Response[any]
// @Failure      500 {object} shared_dto.Response[any]
// @Router       /auth/register [post]
func register(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterRequest

	if err := render.DecodeJSON(r.Body, &req); err != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, shared_dto.Response[any]{
			Success: false,
			Error:   shared.ErrBadRequest,
			Message: shared.T(r.Context(), "shared.error.decode"),
		})
		return
	}

	if err := validate.Struct(&req); err != nil {
		log.Println(err)
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, shared_dto.Response[any]{
			Success: false,
			Error:   shared.ErrValidationFailed,
			Message: shared.T(r.Context(), "shared.error.validate"),
		})
		return
	}

	token, err := svc.Register(r.Context(), req)
	if err != nil {
		log.Println(err)
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, shared_dto.Response[any]{
			Success: false,
			Error:   shared.ErrInternalServer,
			Message: err.Error(),
		})
		return
	}

	render.JSON(w, r, shared_dto.Response[string]{
		Success: true,
		Message: shared.T(r.Context(), "auth.register.success"),
		Data:    &token,
	})
}
