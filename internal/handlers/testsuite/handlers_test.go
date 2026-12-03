package testsuite

import (
	"context"
	"errors"
	"reflect"
	"testing"

	capabilitiesapi "github.com/e2engine/capabilities/api"
	capabilitiesmodel "github.com/e2engine/capabilities/model"
	"go.uber.org/mock/gomock"
)

func TestCreateHandler(t *testing.T) {
	ctrl := gomock.NewController(t)
	capabilities := NewMockCapabilities(ctrl)
	selectors := capabilitiesmodel.TestSelectors{Tags: []string{"smoke"}}
	want := &capabilitiesmodel.TestSuite{ID: "suite-1", Name: "smoke", Selectors: selectors}
	capabilities.EXPECT().CreateTestSuite(gomock.Any(), gomock.Eq(&capabilitiesapi.CreateTestSuiteRequest{
		Name: "smoke", Description: "Smoke tests", Selectors: selectors,
	})).Return(want, nil)

	result, got, err := NewTestSuiteCreateHandler(capabilities).Handle(context.Background(), nil, createRequest{
		Name: "smoke", Description: "Smoke tests", Selectors: selectors,
	})
	if err != nil || result != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Handle() = (%#v, %#v, %v), want (nil, %#v, nil)", result, got, err, want)
	}
}

func TestGetHandler(t *testing.T) {
	ctrl := gomock.NewController(t)
	capabilities := NewMockCapabilities(ctrl)
	want := &capabilitiesmodel.TestSuite{ID: "suite-1", Name: "smoke"}
	capabilities.EXPECT().GetTestSuite(gomock.Any(), "smoke").Return(want, nil)

	result, got, err := NewTestSuiteGetHandler(capabilities).Handle(
		context.Background(), nil, getRequest{Ref: "smoke"},
	)
	if err != nil || result != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Handle() = (%#v, %#v, %v), want (nil, %#v, nil)", result, got, err, want)
	}
}

func TestListHandler(t *testing.T) {
	ctrl := gomock.NewController(t)
	capabilities := NewMockCapabilities(ctrl)
	page := &capabilitiesmodel.TestSuitesPage{
		TestSuites: []capabilitiesmodel.TestSuiteSummary{{ID: "suite-1", Name: "smoke"}},
		Before:     "before", After: "after",
	}
	capabilities.EXPECT().ListTestSuites(gomock.Any(), gomock.Eq(&capabilitiesapi.ListTestSuitesRequest{
		PageSize: 25, Cursor: "cursor", OrderBy: capabilitiesmodel.OrderByName,
		OrderDirection: capabilitiesmodel.OrderDirectionDesc,
	})).Return(page, nil)

	result, got, err := NewTestSuiteListHandler(capabilities).Handle(context.Background(), nil, listRequest{
		PageSize: 25, Cursor: "cursor", OrderBy: capabilitiesmodel.OrderByName,
		OrderDirection: capabilitiesmodel.OrderDirectionDesc,
	})
	want := listResponse{TestSuites: page.TestSuites, Before: "before", After: "after"}
	if err != nil || result != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Handle() = (%#v, %#v, %v), want (nil, %#v, nil)", result, got, err, want)
	}
}

func TestDeleteHandler(t *testing.T) {
	ctrl := gomock.NewController(t)
	capabilities := NewMockCapabilities(ctrl)
	want := &capabilitiesmodel.DeleteTestSuiteResult{ID: "suite-1", Name: "smoke", Version: "1.0.0"}
	capabilities.EXPECT().DeleteTestSuite(gomock.Any(), "smoke").Return(want, nil)

	result, got, err := NewTestSuiteDeleteHandler(capabilities).Handle(
		context.Background(), nil, deleteRequest{Ref: "smoke"},
	)
	if err != nil || result != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("Handle() = (%#v, %#v, %v), want (nil, %#v, nil)", result, got, err, want)
	}
}

func TestHandlersPropagateErrors(t *testing.T) {
	errCapabilities := errors.New("capabilities error")
	tests := []struct {
		name string
		run  func(*MockCapabilities) error
	}{
		{
			name: "create",
			run: func(capabilities *MockCapabilities) error {
				capabilities.EXPECT().CreateTestSuite(gomock.Any(), gomock.Any()).Return(nil, errCapabilities)
				_, _, err := NewTestSuiteCreateHandler(capabilities).Handle(context.Background(), nil, createRequest{})
				return err
			},
		},
		{
			name: "get",
			run: func(capabilities *MockCapabilities) error {
				capabilities.EXPECT().GetTestSuite(gomock.Any(), gomock.Any()).Return(nil, errCapabilities)
				_, _, err := NewTestSuiteGetHandler(capabilities).Handle(context.Background(), nil, getRequest{})
				return err
			},
		},
		{
			name: "list",
			run: func(capabilities *MockCapabilities) error {
				capabilities.EXPECT().ListTestSuites(gomock.Any(), gomock.Any()).Return(nil, errCapabilities)
				_, _, err := NewTestSuiteListHandler(capabilities).Handle(context.Background(), nil, listRequest{})
				return err
			},
		},
		{
			name: "delete",
			run: func(capabilities *MockCapabilities) error {
				capabilities.EXPECT().DeleteTestSuite(gomock.Any(), gomock.Any()).Return(nil, errCapabilities)
				_, _, err := NewTestSuiteDeleteHandler(capabilities).Handle(context.Background(), nil, deleteRequest{})
				return err
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			if err := tt.run(NewMockCapabilities(ctrl)); !errors.Is(err, errCapabilities) {
				t.Errorf("Handle() error = %v, want %v", err, errCapabilities)
			}
		})
	}
}
