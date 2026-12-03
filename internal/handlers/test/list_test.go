package test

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

func TestTestListHandler_Handle(t *testing.T) {
	errCapabilities := errors.New("capabilities error")

	createdAt := time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC)
	updatedAt := time.Date(2026, 10, 2, 11, 0, 0, 0, time.UTC)

	tests := []struct {
		name  string
		input listRequest

		wantRequest *api.ListTestsRequest

		capabilitiesPage *capabilities.TestsPage
		capabilitiesErr  error

		want    listResponse
		wantErr error
	}{
		{
			name: "lists tests",
			input: listRequest{
				PageSize:       25,
				Cursor:         "cursor",
				OrderBy:        capabilities.OrderByName,
				OrderDirection: capabilities.OrderDirectionDesc,
			},
			wantRequest: &api.ListTestsRequest{
				PageSize:       25,
				Cursor:         "cursor",
				OrderBy:        capabilities.OrderByName,
				OrderDirection: capabilities.OrderDirectionDesc,
			},
			capabilitiesPage: &capabilities.TestsPage{
				Tests: []capabilities.TestSummary{
					{
						ID:          "test-1",
						Name:        "create-payment",
						Version:     "1.0.0",
						Description: "Creates a payment",
						Tags:        []string{"payment", "smoke"},
						CreatedAt:   createdAt,
						UpdatedAt:   updatedAt,
					},
					{
						ID:        "test-2",
						Name:      "get-account",
						Version:   "1.0.0",
						Tags:      []string{"account"},
						CreatedAt: createdAt,
						UpdatedAt: updatedAt,
					},
				},
				Before: "before-cursor",
				After:  "after-cursor",
			},
			want: listResponse{
				Tests: []capabilities.TestSummary{
					{
						ID:          "test-1",
						Name:        "create-payment",
						Version:     "1.0.0",
						Description: "Creates a payment",
						Tags:        []string{"payment", "smoke"},
						CreatedAt:   createdAt,
						UpdatedAt:   updatedAt,
					},
					{
						ID:        "test-2",
						Name:      "get-account",
						Version:   "1.0.0",
						Tags:      []string{"account"},
						CreatedAt: createdAt,
						UpdatedAt: updatedAt,
					},
				},
				Before: "before-cursor",
				After:  "after-cursor",
			},
		},
		{
			name:        "passes empty input",
			input:       listRequest{},
			wantRequest: &api.ListTestsRequest{},
			capabilitiesPage: &capabilities.TestsPage{
				Tests: []capabilities.TestSummary{},
			},
			want: listResponse{
				Tests: []capabilities.TestSummary{},
			},
		},
		{
			name: "propagates capabilities error",
			input: listRequest{
				PageSize: 25,
			},
			wantRequest: &api.ListTestsRequest{
				PageSize: 25,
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
				ListTests(
					gomock.Any(),
					gomock.Eq(tt.wantRequest),
				).
				Return(tt.capabilitiesPage, tt.capabilitiesErr)

			handler := NewTestListHandler(capabilitiesService)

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
