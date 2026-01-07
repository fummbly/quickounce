// Package http is for adapting all http handlers
package http

import (
	"encoding/json"
	"net/http"

	JSONParser "github.com/fummbly/quickounce/internal/adapters/json"
	"github.com/fummbly/quickounce/internal/domain"
	"github.com/fummbly/quickounce/internal/service"
)

type UserHandler struct {
	Service service.UserService
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	type response struct {
		Message string
	}

	decoder := json.NewDecoder(r.Body)

	params := JSONParser.CreateUserJSONParams{}

	err := decoder.Decode(&params)
	if err != nil {
		JSONParser.RespondWithError(w, http.StatusInternalServerError, "Failed to decode parameters", err)
	}

	err = h.Service.Register(domain.GenerateUserParams{
		Username: params.Username,
		Email:    params.Email,
		Password: params.Password,
	})
	if err != nil {
		JSONParser.RespondWithError(w, http.StatusInternalServerError, "Failed to create user", err)
	}

	JSONParser.RespondWithJSON(w, http.StatusOK, response{
		Message: "User created",
	})
}
