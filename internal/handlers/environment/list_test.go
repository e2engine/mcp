package environment

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/e2engine/capabilities/api"
	capabilities "github.com/e2engine/capabilities/model"
	"go.uber.org/mock/gomock"
)

func TestEnvironmentListHandler_Handle(t *testing.T) {
	errCapabilities := errors.New("capabilities error")

	createdAt := time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2026, 10, 2, 11, 0, 0, 0, time.UTC)

	tests := []struct {
		name  string
		input listRequest

		wantRequest     *api.ListEnvironmentsRequest
		page            *capabilities.EnvironmentsPage
		capabilitiesErr error

		want    listResponse
		wantErr error
	}{
		{
			name: "returns environments",
			input: listRequest{
				PageSize:       20,
				Cursor:         "cursor",
				OrderBy:        capabilities.OrderByName,
				OrderDirection: capabilities.OrderDirectionDesc,
			},
			wantRequest: &api.ListEnvironmentsRequest{
				PageSize:       20,
				Cursor:         "cursor",
				OrderBy:        capabilities.OrderByName,
				OrderDirection: capabilities.OrderDirectionDesc,
			},
			page: &capabilities.EnvironmentsPage{
				Environments: []capabilities.EnvironmentSummary{
					{
						ID:          "env-1",
						Name:        "payment",
						Version:     "1.0.0",
						Description: "Payment environment",
						CreatedAt:   createdAt,
						UpdatedAt:   updatedAt,
					},
					{
						ID:        "env-2",
						Name:      "account",
						Version:   "1.0.0",
						CreatedAt: createdAt,
						UpdatedAt: updatedAt,
					},
				},
				Before: "before",
				After:  "after",
			},
			want: listResponse{
				Environments: []capabilities.EnvironmentSummary{
					{
						ID:          "env-1",
						Name:        "payment",
						Version:     "1.0.0",
						Description: "Payment environment",
						CreatedAt:   createdAt,
						UpdatedAt:   updatedAt,
					},
					{
						ID:        "env-2",
						Name:      "account",
						Version:   "1.0.0",
						CreatedAt: createdAt,
						UpdatedAt: updatedAt,
					},
				},
				Before: "before",
				After:  "after",
			},
		},
		{
			name:        "passes zero values",
			input:       listRequest{},
			wantRequest: &api.ListEnvironmentsRequest{},
			page: &capabilities.EnvironmentsPage{
				Environments: []capabilities.EnvironmentSummary{},
			},
			want: listResponse{
				Environments: []capabilities.EnvironmentSummary{},
			},
		},
		{
			name: "propagates capabilities error",
			input: listRequest{
				PageSize: 10,
			},
			wantRequest: &api.ListEnvironmentsRequest{
				PageSize: 10,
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
				ListEnvironments(
					gomock.Any(),
					gomock.Eq(tt.wantRequest),
				).
				Return(tt.page, tt.capabilitiesErr)

			handler := NewEnvironmentListHandler(capabilitiesService)

			result, got, err := handler.Handle(
				context.Background(),
				nil,
				tt.input,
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
