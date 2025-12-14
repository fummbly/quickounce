// Package http is for adapting all http handlers
package http

import (
	"encoding/json"
	"net/http"

	JSONParser "github.com/fummbly/quickounce/internal/adapters/json"
	"github.com/fummbly/quickounce/internal/ports"
	"golang.org/x/crypto/bcrypt"
)

type UserHandler struct {
	Service ports.UserService
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	type response struct {
		User JSONParser.UserJSON
	}

	decoder := json.NewDecoder(r.Body)

	params := JSONParser.CreateUserJSONParams{}

	err := decoder.Decode(&params)
	if err != nil {
		JSONParser.RespondWithError(w, http.StatusInternalServerError, "Failed to decode parameters", err)
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(params.Password), 12)
	if err != nil {
		JSONParser.RespondWithError(w, http.StatusInternalServerError, "Failed to hash password", err)
	}

	user, err := h.Service.AddUser(params.Username, params.Email, string(hashedPassword), r.Context())
	if err != nil {
		JSONParser.RespondWithError(w, http.StatusInternalServerError, "Failed to create user", err)
	}

	JSONParser.RespondWithJSON(w, http.StatusOK, response{JSONParser.UserJSON{
		ID:        user.ID,
		Email:     user.Email,
		Username:  user.Username,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}})
}
