package events

import (
	"context"
	"encoding/json"
	"fmt"

	pkgnats "github.com/piresc/gokit/nats"

	"github.com/piresc/app-template/internal/widget/model"
)

const (
	subjectWidgetCreated = "widget.created"
	subjectWidgetUpdated = "widget.updated"
)

// EventPublisher defines the event publishing contract.
type EventPublisher interface {
	PublishWidgetCreated(ctx context.Context, widget *model.Widget) error
	PublishWidgetUpdated(ctx context.Context, widget *model.Widget) error
}

// NATSPublisher implements EventPublisher using gokit/nats.
type NATSPublisher struct {
	publisher *pkgnats.Publisher
}

// NewPublisher creates a NATSPublisher backed by client.
func NewPublisher(client *pkgnats.Client) *NATSPublisher {
	return &NATSPublisher{publisher: pkgnats.NewPublisher(client)}
}

// PublishWidgetCreated publishes a widget.created event.
func (p *NATSPublisher) PublishWidgetCreated(ctx context.Context, widget *model.Widget) error {
	data, err := json.Marshal(widget)
	if err != nil {
		return fmt.Errorf("marshal widget.created: %w", err)
	}
	return p.publisher.Publish(ctx, subjectWidgetCreated, data, widget.ID)
}

// PublishWidgetUpdated publishes a widget.updated event.
func (p *NATSPublisher) PublishWidgetUpdated(ctx context.Context, widget *model.Widget) error {
	data, err := json.Marshal(widget)
	if err != nil {
		return fmt.Errorf("marshal widget.updated: %w", err)
	}
	return p.publisher.Publish(ctx, subjectWidgetUpdated, data, widget.ID+"-updated")
}
