package test

import (
	"context"

	"github.com/e2engine/capabilities/api"
	"github.com/e2engine/capabilities/model"
)

type Capabilities interface {
	ListTests(
		ctx context.Context,
		req *api.ListTestsRequest,
	) (*model.TestsPage, error)
	GetTest(
		ctx context.Context,
		ref string,
	) (*model.Test, error)
	CreateTest(
		ctx context.Context,
		req *api.CreateTestRequest,
	) (*model.Test, error)
	DeleteTest(
		ctx context.Context,
		ref string,
	) (*model.DeleteTestResult, error)
}

//go:generate go run -mod=mod go.uber.org/mock/mockgen -source=capabilities.go -destination=mock_capabilities_test.go -package=test
