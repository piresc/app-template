package main

import (
	"context"
	"log"

	handler "github.com/piresc/app-template/internal/users/handler/grpc"
	"github.com/piresc/app-template/internal/users/repository"
	"github.com/piresc/app-template/internal/users/usecase"
	"github.com/piresc/gokit/bootstrap"
)

// UsersConfig holds service-specific config (none needed beyond base).
type UsersConfig struct{}

func main() {
	app, err := bootstrap.NewGRPCService[UsersConfig]("users")
	if err != nil {
		log.Fatal(err)
	}
	defer app.Shutdown(context.Background()) //nolint:errcheck

	repo := repository.NewRepository(app.DB)
	uc := usecase.NewUsecase(repo, app.Redis, app.MailSender, app.Config.JWT)
	h := handler.NewHandler(uc)

	app.RegisterService(h.Register)
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
