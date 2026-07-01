package main

import (
	"context"
	"log"

	"github.com/piresc/gokit/bootstrap"
	"github.com/piresc/gokit/middleware"

	gwhandler "github.com/piresc/app-template/internal/gateway/handler"
	usersv1 "github.com/piresc/app-template/proto/users/v1"
	widgetv1 "github.com/piresc/app-template/proto/widget/v1"
)

// GatewayConfig holds gateway-specific config (none beyond base).
type GatewayConfig struct{}

func main() {
	app, err := bootstrap.NewHTTPService[GatewayConfig]("gateway")
	if err != nil {
		log.Fatal(err)
	}
	defer app.Shutdown(context.Background()) //nolint:errcheck

	usersGRPC := usersv1.NewUsersServiceClient(app.GRPCConn("users"))
	widgetGRPC := widgetv1.NewWidgetServiceClient(app.GRPCConn("widget"))

	mw := middleware.NewMiddleware(app.Logger, app.Tracer)
	gwhandler.RegisterRoutes(app.Engine, mw, app.Config.JWT.Secret, usersGRPC, widgetGRPC)

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
