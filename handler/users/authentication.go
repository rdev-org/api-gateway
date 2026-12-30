package users

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/rdev-org/api-gateway/dto"
	pb "github.com/rdev-org/contracts/pb/users"
	"github.com/rdev-org/helpers/parse"
	"github.com/rdev-org/helpers/response"
)

type AuthenticationHandler struct {
	pb.AuthenticationClient
}

func NewAuthenticationHandler(c pb.AuthenticationClient) *AuthenticationHandler {
	if c == nil {
		log.Fatalf("[Handler] - failed to create authentication handler: authentication service client is nil")
	}

	return &AuthenticationHandler{
		AuthenticationClient: c,
	}
}

// @router /login [POST]
func (h *AuthenticationHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.ResponseError(w, http.StatusBadRequest, err.Error())
		return
	}

	parsedCtx, err := parse.ParseCtxToStruct(r)
	if err != nil {
		response.ResponseError(w, http.StatusBadRequest, err.Error())
		return
	}

	grpcRes, grpcErr := h.AuthenticationClient.Login(r.Context(), &pb.LoginReq{
		Context:  parsedCtx,
		Username: req.Username,
		Password: req.Password,
	})

	if grpcErr != nil {
		response.ResponseParseGRPCError(w, grpcErr)
		return
	}

	response.ResponseOk(w, grpcRes)
}
