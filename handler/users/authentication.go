package users

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/rdev-org/api-gateway/dto"
	pb "github.com/rdev-org/contracts/pb/users"
	"github.com/rdev-org/helpers/parse"
	"github.com/rdev-org/helpers/response"
)

const maxLoginBodyBytes = 1 << 20 // 1 MiB

type AuthenticationHandler struct {
	client pb.AuthenticationClient
}

func NewAuthenticationHandler(c pb.AuthenticationClient) (*AuthenticationHandler, error) {
	if c == nil {
		return nil, errors.New("authentication service client is nil")
	}

	return &AuthenticationHandler{client: c}, nil
}

// @router /login [POST]
func (h *AuthenticationHandler) Login(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxLoginBodyBytes)

	var req dto.LoginRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			response.ResponseError(w, http.StatusRequestEntityTooLarge, "request body too large")
			return
		}
		response.ResponseError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		response.ResponseError(w, http.StatusBadRequest, "request body must contain a single JSON object")
		return
	}

	username := strings.TrimSpace(req.Username)
	if username == "" || req.Password == "" {
		response.ResponseError(w, http.StatusBadRequest, "username and password are required")
		return
	}

	parsedCtx, err := parse.ParseCtxToStruct(r)
	if err != nil {
		response.ResponseError(w, http.StatusBadRequest, "invalid request context")
		return
	}

	grpcCtx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	grpcRes, grpcErr := h.client.Login(grpcCtx, &pb.LoginReq{
		Context:  parsedCtx,
		Username: username,
		Password: req.Password,
	})
	if grpcErr != nil {
		response.ResponseParseGRPCError(w, grpcErr)
		return
	}

	response.ResponseOk(w, grpcRes)
}
