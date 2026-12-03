package environment

import (
	"context"

	"github.com/e2engine/capabilities/api"
	"github.com/e2engine/capabilities/model"
)

type Capabilities interface {
	ListEnvironments(
		ctx context.Context,
		req *api.ListEnvironmentsRequest,
	) (*model.EnvironmentsPage, error)
	GetEnvironment(
		ctx context.Context,
		ref string,
	) (*model.Environment, error)
	CreateEnvironment(
		ctx context.Context,
		req *api.CreateEnvironmentRequest,
	) (*model.Environment, error)
	DeleteEnvironment(
		ctx context.Context,
		ref string,
	) (*model.DeleteEnvironmentResult, error)
}

//go:generate go run -mod=mod go.uber.org/mock/mockgen -source=capabilities.go -destination=mock_capabilities_test.go -package=environment
