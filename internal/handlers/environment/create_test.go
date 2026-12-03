package environment

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	capabilitiesapi "github.com/e2engine/capabilities/api"
	capabilitiesmodel "github.com/e2engine/capabilities/model"
	"go.uber.org/mock/gomock"
)

func TestEnvironmentCreateHandler_Handle(t *testing.T) {
	errCapabilities := errors.New("capabilities error")

	createdAt := time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2026, 10, 2, 11, 0, 0, 0, time.UTC)

	tests := []struct {
		name string
		req  createRequest

		wantRequest     *capabilitiesapi.CreateEnvironmentRequest
		environment     *capabilitiesmodel.Environment
		capabilitiesErr error

		want    *capabilitiesmodel.Environment
		wantErr error
	}{
		{
			name: "creates environment",
			req: createRequest{
				Name:        "payment",
				Description: "Payment environment",
				Services: []capabilitiesmodel.EnvironmentService{
					{
						ID:           "payment-api",
						Kind:         capabilitiesmodel.ServiceKindHTTP,
						Mode:         capabilitiesmodel.ServiceModeReal,
						E2EnginePort: 8080,
						Target:       "http://localhost:8080",
					},
				},
			},
			wantRequest: &capabilitiesapi.CreateEnvironmentRequest{
				Name:        "payment",
				Description: "Payment environment",
				Services: []capabilitiesmodel.EnvironmentService{
					{
						ID:           "payment-api",
						Kind:         capabilitiesmodel.ServiceKindHTTP,
						Mode:         capabilitiesmodel.ServiceModeReal,
						E2EnginePort: 8080,
						Target:       "http://localhost:8080",
					},
				},
			},
			environment: &capabilitiesmodel.Environment{
				ID:          "env-1",
				Name:        "payment",
				Version:     "1.0.0",
				Description: "Payment environment",
				Services: []capabilitiesmodel.EnvironmentService{
					{
						ID:           "payment-api",
						Kind:         capabilitiesmodel.ServiceKindHTTP,
						Mode:         capabilitiesmodel.ServiceModeReal,
						E2EnginePort: 8080,
						Target:       "http://localhost:8080",
					},
				},
				CreatedAt: createdAt,
				UpdatedAt: updatedAt,
			},
			want: &capabilitiesmodel.Environment{
				ID:          "env-1",
				Name:        "payment",
				Version:     "1.0.0",
				Description: "Payment environment",
				Services: []capabilitiesmodel.EnvironmentService{
					{
						ID:           "payment-api",
						Kind:         capabilitiesmodel.ServiceKindHTTP,
						Mode:         capabilitiesmodel.ServiceModeReal,
						E2EnginePort: 8080,
						Target:       "http://localhost:8080",
					},
				},
				CreatedAt: createdAt,
				UpdatedAt: updatedAt,
			},
		},
		{
			name:        "passes empty values",
			req:         createRequest{},
			wantRequest: &capabilitiesapi.CreateEnvironmentRequest{},
			environment: &capabilitiesmodel.Environment{},
			want:        &capabilitiesmodel.Environment{},
		},
		{
			name: "propagates capabilities error",
			req: createRequest{
				Name: "payment",
			},
			wantRequest: &capabilitiesapi.CreateEnvironmentRequest{
				Name: "payment",
			},
			capabilitiesErr: errCapabilities,
			wantErr:         errCapabilities,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)

			capabilitiesService := NewMockCapabilities(ctrl)

			capabilitiesService.
				EXPECT().
				CreateEnvironment(
					gomock.Any(),
					gomock.Eq(tt.wantRequest),
				).
				Return(tt.environment, tt.capabilitiesErr)

			handler := NewEnvironmentCreateHandler(capabilitiesService)

			result, got, err := handler.Handle(
				context.Background(),
				nil,
				tt.req,
			)

			if !errors.Is(err, tt.wantErr) {
				t.Errorf(
					"Handle() error = %v, want %v",
					err,
					tt.wantErr,
				)
			}

			if result != nil {
				t.Errorf(
					"Handle() result = %#v, want nil",
					result,
				)
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"Handle() output = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}
