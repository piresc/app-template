package handler

import (
	"context"

	"google.golang.org/grpc"

	"github.com/piresc/app-template/internal/widget/model"
	"github.com/piresc/app-template/internal/widget/usecase"
	widgetv1 "github.com/piresc/app-template/proto/widget/v1"
)

// Handler implements widgetv1.WidgetServiceServer.
type Handler struct {
	widgetv1.UnimplementedWidgetServiceServer
	uc usecase.Usecase
}

// NewHandler constructs a Handler.
func NewHandler(uc usecase.Usecase) *Handler {
	return &Handler{uc: uc}
}

// Register wires the handler into a gRPC server.
func (h *Handler) Register(s *grpc.Server) {
	widgetv1.RegisterWidgetServiceServer(s, h)
}

// CreateWidget handles the CreateWidget RPC.
func (h *Handler) CreateWidget(ctx context.Context, req *widgetv1.CreateWidgetRequest) (*widgetv1.WidgetResponse, error) {
	widget, err := h.uc.CreateWidget(ctx, usecase.CreateWidgetRequest{
		OwnerID:        req.GetOwnerId(),
		Name:           req.GetName(),
		Quantity:       req.GetQuantity(),
		IdempotencyKey: req.GetIdempotencyKey(),
	})
	if err != nil {
		return nil, mapError(err)
	}
	return &widgetv1.WidgetResponse{Widget: modelToProto(widget)}, nil
}

// GetWidget handles the GetWidget RPC.
func (h *Handler) GetWidget(ctx context.Context, req *widgetv1.GetWidgetRequest) (*widgetv1.WidgetResponse, error) {
	widget, err := h.uc.GetWidget(ctx, req.GetId())
	if err != nil {
		return nil, mapError(err)
	}
	return &widgetv1.WidgetResponse{Widget: modelToProto(widget)}, nil
}

// ListWidgets handles the ListWidgets RPC.
func (h *Handler) ListWidgets(ctx context.Context, req *widgetv1.ListWidgetsRequest) (*widgetv1.ListWidgetsResponse, error) {
	widgets, err := h.uc.ListWidgets(ctx, req.GetOwnerId(), int(req.GetLimit()))
	if err != nil {
		return nil, mapError(err)
	}
	protos := make([]*widgetv1.Widget, 0, len(widgets))
	for _, w := range widgets {
		protos = append(protos, modelToProto(w))
	}
	return &widgetv1.ListWidgetsResponse{Widgets: protos}, nil
}

// UpdateWidget handles the UpdateWidget RPC.
func (h *Handler) UpdateWidget(ctx context.Context, req *widgetv1.UpdateWidgetRequest) (*widgetv1.WidgetResponse, error) {
	widget, err := h.uc.UpdateWidget(ctx, usecase.UpdateWidgetRequest{
		ID:       req.GetId(),
		Name:     req.GetName(),
		Quantity: req.GetQuantity(),
	})
	if err != nil {
		return nil, mapError(err)
	}
	return &widgetv1.WidgetResponse{Widget: modelToProto(widget)}, nil
}

// modelToProto converts a model.Widget to its proto representation.
func modelToProto(w *model.Widget) *widgetv1.Widget {
	return &widgetv1.Widget{
		Id:        w.ID,
		OwnerId:   w.OwnerID,
		Name:      w.Name,
		Quantity:  w.Quantity,
		CreatedAt: w.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: w.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}
