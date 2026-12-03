package test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	capabilitiesapi "github.com/e2engine/capabilities/api"
	capabilitiesmodel "github.com/e2engine/capabilities/model"
	"go.uber.org/mock/gomock"
)

func TestTestCreateHandler_Handle(t *testing.T) {
	errCapabilities := errors.New("capabilities error")

	count := 1

	tests := []struct {
		name string
		req  createRequest

		wantRequest *capabilitiesapi.CreateTestRequest

		capabilitiesTest *capabilitiesmodel.Test
		capabilitiesErr  error

		want    *capabilitiesmodel.Test
		wantErr error
	}{
		{
			name: "creates test",
			req: createRequest{
				Name:        "create-payment",
				Description: "Creates a payment",
				Tags:        []string{"payment", "smoke"},
				Request: capabilitiesmodel.TestRequest{
					HTTP: &capabilitiesmodel.HTTPRequest{
						Method: "POST",
						URL:    "http://payment-api:8080/payments",
						Query: map[string][]string{
							"source": {"test"},
						},
						Headers: map[string][]string{
							"Content-Type":  {"application/json"},
							"Authorization": {"Bearer token"},
						},
						Body: `{"amount":100}`,
					},
				},
				Expect: capabilitiesmodel.TestExpect{
					HTTP: &capabilitiesmodel.HTTPResponsePattern{
						StatusCode: 201,
						Body:       stringMatcher(`{"status":"created"}`),
					},
					Calls: []capabilitiesmodel.ServiceExpectedCalls{
						{
							ServiceID: "fraud",
							Count:     &count,
							HTTP: &capabilitiesmodel.HTTPRequestPattern{
								Method: "POST",
								Path:   "/check",
								Query: map[string][]string{
									"source": {"payment"},
								},
								Headers: map[string][]capabilitiesmodel.StringMatcher{
									"Content-Type": {{Operator: capabilitiesmodel.StringMatchOperatorEquals, Value: "application/json"}},
								},
								Body: stringMatcher(`{"amount":100}`),
							},
						},
					},
				},
			},
			wantRequest: &capabilitiesapi.CreateTestRequest{
				Name:        "create-payment",
				Description: "Creates a payment",
				Tags:        []string{"payment", "smoke"},
				Request: capabilitiesmodel.TestRequest{
					HTTP: &capabilitiesmodel.HTTPRequest{
						Method: "POST",
						URL:    "http://payment-api:8080/payments",
						Query: map[string][]string{
							"source": {"test"},
						},
						Headers: map[string][]string{
							"Content-Type":  {"application/json"},
							"Authorization": {"Bearer token"},
						},
						Body: `{"amount":100}`,
					},
				},
				Expect: capabilitiesmodel.TestExpect{
					HTTP: &capabilitiesmodel.HTTPResponsePattern{
						StatusCode: 201,
						Body:       stringMatcher(`{"status":"created"}`),
					},
					Calls: []capabilitiesmodel.ServiceExpectedCalls{
						{
							ServiceID: "fraud",
							Count:     &count,
							HTTP: &capabilitiesmodel.HTTPRequestPattern{
								Method: "POST",
								Path:   "/check",
								Query: map[string][]string{
									"source": {"payment"},
								},
								Headers: map[string][]capabilitiesmodel.StringMatcher{
									"Content-Type": {{Operator: capabilitiesmodel.StringMatchOperatorEquals, Value: "application/json"}},
								},
								Body: stringMatcher(`{"amount":100}`),
							},
						},
					},
				},
			},
			capabilitiesTest: &capabilitiesmodel.Test{
				ID:          "test-1",
				Name:        "create-payment",
				Version:     "1.0.0",
				Description: "Creates a payment",
				Tags:        []string{"payment", "smoke"},
				Request: capabilitiesmodel.TestRequest{
					HTTP: &capabilitiesmodel.HTTPRequest{
						Method: "POST",
						URL:    "http://payment-api:8080/payments",
						Body:   `{"amount":100}`,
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
				Name:        "create-payment",
				Version:     "1.0.0",
				Description: "Creates a payment",
				Tags:        []string{"payment", "smoke"},
				Request: capabilitiesmodel.TestRequest{
					HTTP: &capabilitiesmodel.HTTPRequest{
						Method: "POST",
						URL:    "http://payment-api:8080/payments",
						Body:   `{"amount":100}`,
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
			name:        "passes empty values",
			req:         createRequest{},
			wantRequest: &capabilitiesapi.CreateTestRequest{},
			capabilitiesTest: &capabilitiesmodel.Test{
				ID:      "test-2",
				Name:    "test",
				Version: "1.0.0",
			},
			want: &capabilitiesmodel.Test{
				ID:      "test-2",
				Name:    "test",
				Version: "1.0.0",
			},
		},
		{
			name: "propagates capabilities error",
			req: createRequest{
				Name: "invalid-test",
			},
			wantRequest: &capabilitiesapi.CreateTestRequest{
				Name: "invalid-test",
			},
			capabilitiesErr: errCapabilities,
			wantErr:         errCapabilities,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)

			capabilities := NewMockCapabilities(ctrl)

			capabilities.
				EXPECT().
				CreateTest(
					gomock.Any(),
					gomock.Eq(tt.wantRequest),
				).
				Return(tt.capabilitiesTest, tt.capabilitiesErr)

			handler := NewTestCreateHandler(capabilities)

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
					"Handle() test = %#v, want %#v",
					got,
					tt.want,
				)
			}
		})
	}
}
