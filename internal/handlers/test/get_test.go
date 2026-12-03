package test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	capabilitiesmodel "github.com/e2engine/capabilities/model"
	"go.uber.org/mock/gomock"
)

func TestTestGetHandler_Handle(t *testing.T) {
	errCapabilities := errors.New("capabilities error")

	tests := []struct {
		name string
		req  getRequest

		capabilitiesTest *capabilitiesmodel.Test
		capabilitiesErr  error

		want    *capabilitiesmodel.Test
		wantErr error
	}{
		{
			name: "gets test",
			req: getRequest{
				Ref: "payment",
			},
			capabilitiesTest: &capabilitiesmodel.Test{
				ID:          "test-1",
				Name:        "payment",
				Version:     "1.0.0",
				Description: "Creates a payment",
				Tags:        []string{"payment", "smoke"},
				Request: capabilitiesmodel.TestRequest{
					HTTP: &capabilitiesmodel.HTTPRequest{
						Method: "POST",
						URL:    "http://payment-api:8080/payments",
						Headers: map[string][]string{
							"Content-Type": {"application/json"},
						},
						Body: `{"amount":100}`,
					},
				},
				Expect: capabilitiesmodel.TestExpect{
					HTTP: &capabilitiesmodel.HTTPResponsePattern{
						StatusCode: 201,
						Body:       stringMatcher(`{"status":"created"}`),
					},
					Calls: []capabilitiesmodel.ServiceExpectedCalls{},
				},
			},
			want: &capabilitiesmodel.Test{
				ID:          "test-1",
				Name:        "payment",
				Version:     "1.0.0",
				Description: "Creates a payment",
				Tags:        []string{"payment", "smoke"},
				Request: capabilitiesmodel.TestRequest{
					HTTP: &capabilitiesmodel.HTTPRequest{
						Method: "POST",
						URL:    "http://payment-api:8080/payments",
						Headers: map[string][]string{
							"Content-Type": {"application/json"},
						},
						Body: `{"amount":100}`,
					},
				},
				Expect: capabilitiesmodel.TestExpect{
					HTTP: &capabilitiesmodel.HTTPResponsePattern{
						StatusCode: 201,
						Body:       stringMatcher(`{"status":"created"}`),
					},
					Calls: []capabilitiesmodel.ServiceExpectedCalls{},
				},
			},
		},
		{
			name: "propagates capabilities error",
			req: getRequest{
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
				GetTest(
					gomock.Any(),
					tt.req.Ref,
				).
				Return(tt.capabilitiesTest, tt.capabilitiesErr)

			handler := NewTestGetHandler(capabilitiesService)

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
