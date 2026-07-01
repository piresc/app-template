package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/piresc/gokit/apperror"
	"github.com/piresc/gokit/httperror"
	"github.com/piresc/gokit/middleware"
	"github.com/piresc/gokit/response"

	usersv1 "github.com/piresc/app-template/proto/users/v1"
)

// UsersHandler translates REST requests to Users gRPC calls.
type UsersHandler struct {
	users usersv1.UsersServiceClient
}

// NewUsersHandler constructs a UsersHandler.
func NewUsersHandler(users usersv1.UsersServiceClient) *UsersHandler {
	return &UsersHandler{users: users}
}

// RequestOTP handles POST /auth/otp/request.
func (h *UsersHandler) RequestOTP(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httperror.Write(c, apperror.BadRequest("invalid request body"))
		return
	}
	_, err := h.users.RequestOTP(c.Request.Context(), &usersv1.RequestOTPRequest{Email: req.Email})
	if err != nil {
		httperror.Write(c, mapGRPCError(err))
		return
	}
	response.Success(c, http.StatusOK, gin.H{"sent": true})
}

// VerifyOTP handles POST /auth/otp/verify.
func (h *UsersHandler) VerifyOTP(c *gin.Context) {
	var req struct {
		Email string `json:"email" binding:"required,email"`
		Code  string `json:"code"  binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httperror.Write(c, apperror.BadRequest("invalid request body"))
		return
	}
	resp, err := h.users.VerifyOTP(c.Request.Context(), &usersv1.VerifyOTPRequest{
		Email: req.Email,
		Code:  req.Code,
	})
	if err != nil {
		httperror.Write(c, mapGRPCError(err))
		return
	}
	response.Success(c, http.StatusOK, gin.H{
		"token":   resp.GetToken(),
		"user_id": resp.GetUserId(),
		"role":    resp.GetRole(),
	})
}

// GetMe handles GET /users/me — user_id comes from JWT middleware.
func (h *UsersHandler) GetMe(c *gin.Context) {
	userID := c.GetString(middleware.KeyUserID)
	resp, err := h.users.GetUser(c.Request.Context(), &usersv1.GetUserRequest{UserId: userID})
	if err != nil {
		httperror.Write(c, mapGRPCError(err))
		return
	}
	response.Success(c, http.StatusOK, resp.GetUser())
}

// UpdateMe handles PUT /users/me — user_id comes from JWT middleware.
func (h *UsersHandler) UpdateMe(c *gin.Context) {
	userID := c.GetString(middleware.KeyUserID)
	var req struct {
		Name string `json:"name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httperror.Write(c, apperror.BadRequest("invalid request body"))
		return
	}
	role := c.GetString(middleware.KeyRole)
	resp, err := h.users.UpdateUser(c.Request.Context(), &usersv1.UpdateUserRequest{
		UserId: userID,
		Name:   req.Name,
		Role:   role,
	})
	if err != nil {
		httperror.Write(c, mapGRPCError(err))
		return
	}
	response.Success(c, http.StatusOK, resp.GetUser())
}

// Update handles PUT /users/:id (admin).
func (h *UsersHandler) Update(c *gin.Context) {
	userID := c.Param("id")
	var req struct {
		Name string `json:"name"`
		Role string `json:"role"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httperror.Write(c, apperror.BadRequest("invalid request body"))
		return
	}
	resp, err := h.users.UpdateUser(c.Request.Context(), &usersv1.UpdateUserRequest{
		UserId: userID,
		Name:   req.Name,
		Role:   req.Role,
	})
	if err != nil {
		httperror.Write(c, mapGRPCError(err))
		return
	}
	response.Success(c, http.StatusOK, resp.GetUser())
}

// mapGRPCError converts a gRPC status error to an AppError.
func mapGRPCError(err error) error {
	st, ok := status.FromError(err)
	if !ok {
		return apperror.Internal(err.Error())
	}
	switch st.Code() {
	case codes.NotFound:
		return apperror.NotFound(st.Message())
	case codes.InvalidArgument:
		return apperror.BadRequest(st.Message())
	case codes.AlreadyExists:
		return apperror.Conflict(st.Message())
	case codes.PermissionDenied:
		return apperror.Forbidden(st.Message())
	case codes.Unauthenticated:
		return apperror.New("UNAUTHORIZED", st.Message(), http.StatusUnauthorized)
	default:
		return apperror.Internal(st.Message())
	}
}
