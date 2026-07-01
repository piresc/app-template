package tasks

import (
	"context"
	"encoding/json"
	"fmt"

	pkgasynq "github.com/piresc/gokit/asynq"
)

const (
	taskTypeWidgetNotification = "widget:notification"
)

// TaskEnqueuer defines the async task enqueueing contract.
type TaskEnqueuer interface {
	EnqueueWidgetNotification(ctx context.Context, widgetID, ownerID string) error
}

// notificationPayload is the asynq task payload.
type notificationPayload struct {
	WidgetID string `json:"widget_id"`
	OwnerID  string `json:"owner_id"`
}

// AsynqEnqueuer implements TaskEnqueuer using gokit/asynq.
type AsynqEnqueuer struct {
	client *pkgasynq.Client
}

// NewEnqueuer creates an AsynqEnqueuer backed by client.
func NewEnqueuer(client *pkgasynq.Client) *AsynqEnqueuer {
	return &AsynqEnqueuer{client: client}
}

// EnqueueWidgetNotification enqueues an async notification task for the given widget.
func (e *AsynqEnqueuer) EnqueueWidgetNotification(ctx context.Context, widgetID, ownerID string) error {
	payload, err := json.Marshal(notificationPayload{WidgetID: widgetID, OwnerID: ownerID})
	if err != nil {
		return fmt.Errorf("marshal notification payload: %w", err)
	}
	_, err = e.client.Enqueue(ctx, taskTypeWidgetNotification, payload, 0)
	if err != nil {
		return fmt.Errorf("enqueue widget notification: %w", err)
	}
	return nil
}
