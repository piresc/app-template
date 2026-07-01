package constants

import "github.com/piresc/gokit/apperror"

// Sentinel errors for the widget service.
var (
	ErrWidgetNotFound = apperror.NotFound("widget not found")
	ErrWidgetExists   = apperror.Conflict("widget already exists")
	ErrWidgetLocked   = apperror.New("WIDGET_LOCKED", "widget is locked by another operation", 409)
)
