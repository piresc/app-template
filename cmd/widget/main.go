package main

import (
	"context"
	"log"

	"github.com/piresc/gokit/bootstrap"
	"github.com/piresc/gokit/circuitbreaker"
	"github.com/piresc/gokit/grpcclient"
	"github.com/piresc/gokit/redislock"
	"github.com/piresc/gokit/retry"

	usersv1 "github.com/piresc/app-template/proto/users/v1"

	grpcgw "github.com/piresc/app-template/internal/widget/gateway/grpc"
	eventsgw "github.com/piresc/app-template/internal/widget/gateway/events"
	tasksgw "github.com/piresc/app-template/internal/widget/gateway/tasks"
	handler "github.com/piresc/app-template/internal/widget/handler/grpc"
	"github.com/piresc/app-template/internal/widget/repository"
	"github.com/piresc/app-template/internal/widget/usecase"
)

// lockerAdapter adapts redislock.Locker to the usecase.Locker interface.
type lockerAdapter struct {
	inner *redislock.Locker
}

func (l *lockerAdapter) Acquire(ctx context.Context, key string) (usecase.Lock, error) {
	return l.inner.Acquire(ctx, key)
}

func main() {
	app, err := bootstrap.NewGRPCService[usecase.WidgetConfig]("widget")
	if err != nil {
		log.Fatal(err)
	}
	defer app.Shutdown(context.Background()) //nolint:errcheck

	// Build gRPC connection to users service.
	usersTarget := "localhost:9001"
	if t, ok := app.Config.GRPCClients["users"]; ok {
		usersTarget = t.Target
	}
	usersConn, err := grpcclient.Dial(context.Background(), grpcclient.ClientConfig{
		Target: usersTarget,
		Logger: app.Logger,
	})
	if err != nil {
		log.Fatalf("dial users service: %v", err)
	}

	// Build dependencies.
	repo := repository.NewRepository(app.DB)

	locker, err := redislock.NewLocker(app.Redis, redislock.Config{
		Prefix:        "widget",
		TTL:           10e9, // 10 seconds
		RetryAttempts: 3,
		RetryDelay:    50e6, // 50ms
	})
	if err != nil {
		log.Fatalf("redis locker: %v", err)
	}

	cb := circuitbreaker.New(circuitbreaker.Config{Name: "widget-users"})
	usersClient := grpcgw.NewUsersClient(
		usersv1.NewUsersServiceClient(usersConn),
		cb,
		retry.DefaultConfig(),
	)

	publisher := eventsgw.NewPublisher(app.NATSClient)
	enqueuer := tasksgw.NewEnqueuer(app.AsynqClient)

	uc := usecase.NewUsecase(
		repo,
		app.Redis,
		&lockerAdapter{inner: locker},
		usersClient,
		publisher,
		enqueuer,
		app.Config.Service,
	)

	h := handler.NewHandler(uc)
	app.RegisterService(h.Register)

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
