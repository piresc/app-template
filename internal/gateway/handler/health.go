package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/status"

	usersv1 "github.com/piresc/app-template/proto/users/v1"
	widgetv1 "github.com/piresc/app-template/proto/widget/v1"
)

// DeepHealthHandler pings all backend gRPC services and reports their status.
type DeepHealthHandler struct {
	users  usersv1.UsersServiceClient
	widget widgetv1.WidgetServiceClient
}

// NewDeepHealthHandler constructs a DeepHealthHandler.
func NewDeepHealthHandler(
	users usersv1.UsersServiceClient,
	widget widgetv1.WidgetServiceClient,
) *DeepHealthHandler {
	return &DeepHealthHandler{users: users, widget: widget}
}

// DeepHealth handles GET /health/deep — pings all backend services.
// Any gRPC status response (even an error) proves the backend is reachable.
func (h *DeepHealthHandler) DeepHealth(c *gin.Context) {
	ctx := c.Request.Context()
	checks := make(map[string]string)
	allOK := true

	_, err := h.users.GetUser(ctx, &usersv1.GetUserRequest{UserId: ""})
	if err == nil || isGRPCStatusError(err) {
		checks["users"] = "ok"
	} else {
		checks["users"] = "unreachable"
		allOK = false
	}

	_, err = h.widget.GetWidget(ctx, &widgetv1.GetWidgetRequest{Id: ""})
	if err == nil || isGRPCStatusError(err) {
		checks["widget"] = "ok"
	} else {
		checks["widget"] = "unreachable"
		allOK = false
	}

	httpStatus := http.StatusOK
	overallStatus := "ok"
	if !allOK {
		httpStatus = http.StatusServiceUnavailable
		overallStatus = "degraded"
	}

	c.JSON(httpStatus, gin.H{
		"status":   overallStatus,
		"backends": checks,
	})
}

// isGRPCStatusError returns true when err is a gRPC status error, meaning the
// backend responded over the wire (regardless of status code).
func isGRPCStatusError(err error) bool {
	_, ok := status.FromError(err)
	return ok
}
