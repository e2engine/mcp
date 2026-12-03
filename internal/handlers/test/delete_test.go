package test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	capabilitiesmodel "github.com/e2engine/capabilities/model"
	"go.uber.org/mock/gomock"
)

func TestTestDeleteHandler_Handle(t *testing.T) {
	errCapabilities := errors.New("capabilities error")

	tests := []struct {
		name string
		req  deleteRequest

		deleteResult    *capabilitiesmodel.DeleteTestResult
		capabilitiesErr error

		want    *capabilitiesmodel.DeleteTestResult
		wantErr error
	}{
		{
			name: "deletes test",
			req: deleteRequest{
				Ref: "payment",
			},
			deleteResult: &capabilitiesmodel.DeleteTestResult{
				ID:      "test-1",
				Name:    "payment",
				Version: "1.0.0",
			},
			want: &capabilitiesmodel.DeleteTestResult{
				ID:      "test-1",
				Name:    "payment",
				Version: "1.0.0",
			},
		},
		{
			name: "propagates capabilities error",
			req: deleteRequest{
				Ref: "missing",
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
				DeleteTest(
					gomock.Any(),
					tt.req.Ref,
				).
				Return(tt.deleteResult, tt.capabilitiesErr)

			handler := NewTestDeleteHandler(capabilitiesService)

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
