package grpcgw

import (
	"context"
	"fmt"

	"github.com/piresc/gokit/circuitbreaker"
	"github.com/piresc/gokit/retry"

	usersv1 "github.com/piresc/app-template/proto/users/v1"
)

// UsersGateway defines the contract for validating widget owners via the users service.
type UsersGateway interface {
	ValidateOwner(ctx context.Context, userID string) error
}

// UsersClient wraps the users gRPC client with circuit-breaker and retry.
type UsersClient struct {
	client usersv1.UsersServiceClient
	cb     *circuitbreaker.CircuitBreaker
	retry  retry.Config
}

// NewUsersClient creates a UsersClient with the given gRPC client, circuit breaker, and retry config.
func NewUsersClient(
	client usersv1.UsersServiceClient,
	cb *circuitbreaker.CircuitBreaker,
	retryCfg retry.Config,
) *UsersClient {
	return &UsersClient{
		client: client,
		cb:     cb,
		retry:  retryCfg,
	}
}

// ValidateOwner checks that userID exists in the users service.
// The call is wrapped in a circuit breaker and retried on transient failures.
func (c *UsersClient) ValidateOwner(ctx context.Context, userID string) error {
	return c.cb.Execute(func() error {
		return retry.Do(ctx, c.retry, func() error {
			_, err := c.client.GetUser(ctx, &usersv1.GetUserRequest{UserId: userID})
			if err != nil {
				return fmt.Errorf("get user %s: %w", userID, err)
			}
			return nil
		})
	})
}
