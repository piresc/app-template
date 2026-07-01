package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/piresc/gokit/apperror"
	"github.com/piresc/gokit/httperror"
	"github.com/piresc/gokit/middleware"
	"github.com/piresc/gokit/response"

	widgetv1 "github.com/piresc/app-template/proto/widget/v1"
)

// WidgetHandler translates REST requests to Widget gRPC calls.
type WidgetHandler struct {
	widget widgetv1.WidgetServiceClient
}

// NewWidgetHandler constructs a WidgetHandler.
func NewWidgetHandler(widget widgetv1.WidgetServiceClient) *WidgetHandler {
	return &WidgetHandler{widget: widget}
}

// Create handles POST /widgets.
func (h *WidgetHandler) Create(c *gin.Context) {
	ownerID := c.GetString(middleware.KeyUserID)
	var req struct {
		Name           string `json:"name"            binding:"required"`
		Quantity       int32  `json:"quantity"        binding:"required"`
		IdempotencyKey string `json:"idempotency_key"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httperror.Write(c, apperror.BadRequest("invalid request body"))
		return
	}
	resp, err := h.widget.CreateWidget(c.Request.Context(), &widgetv1.CreateWidgetRequest{
		OwnerId:        ownerID,
		Name:           req.Name,
		Quantity:       req.Quantity,
		IdempotencyKey: req.IdempotencyKey,
	})
	if err != nil {
		httperror.Write(c, mapGRPCError(err))
		return
	}
	response.Success(c, http.StatusCreated, resp.GetWidget())
}

// Get handles GET /widgets/:id.
func (h *WidgetHandler) Get(c *gin.Context) {
	id := c.Param("id")
	resp, err := h.widget.GetWidget(c.Request.Context(), &widgetv1.GetWidgetRequest{Id: id})
	if err != nil {
		httperror.Write(c, mapGRPCError(err))
		return
	}
	response.Success(c, http.StatusOK, resp.GetWidget())
}

// List handles GET /widgets.
func (h *WidgetHandler) List(c *gin.Context) {
	ownerID := c.GetString(middleware.KeyUserID)
	resp, err := h.widget.ListWidgets(c.Request.Context(), &widgetv1.ListWidgetsRequest{
		OwnerId: ownerID,
		Limit:   20,
	})
	if err != nil {
		httperror.Write(c, mapGRPCError(err))
		return
	}
	response.Success(c, http.StatusOK, resp.GetWidgets())
}

// Update handles PUT /widgets/:id (admin).
func (h *WidgetHandler) Update(c *gin.Context) {
	id := c.Param("id")
	var req struct {
		Name     string `json:"name"`
		Quantity int32  `json:"quantity"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		httperror.Write(c, apperror.BadRequest("invalid request body"))
		return
	}
	resp, err := h.widget.UpdateWidget(c.Request.Context(), &widgetv1.UpdateWidgetRequest{
		Id:       id,
		Name:     req.Name,
		Quantity: req.Quantity,
	})
	if err != nil {
		httperror.Write(c, mapGRPCError(err))
		return
	}
	response.Success(c, http.StatusOK, resp.GetWidget())
}
