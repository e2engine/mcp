package testsuite

import (
	"context"

	"github.com/e2engine/capabilities/api"
	"github.com/e2engine/capabilities/model"
)

type Capabilities interface {
	ListTestSuites(
		ctx context.Context,
		req *api.ListTestSuitesRequest,
	) (*model.TestSuitesPage, error)
	GetTestSuite(ctx context.Context, ref string) (*model.TestSuite, error)
	CreateTestSuite(
		ctx context.Context,
		req *api.CreateTestSuiteRequest,
	) (*model.TestSuite, error)
	DeleteTestSuite(ctx context.Context, ref string) (*model.DeleteTestSuiteResult, error)
}

//go:generate go run -mod=mod go.uber.org/mock/mockgen -source=capabilities.go -destination=mock_capabilities_test.go -package=testsuite
