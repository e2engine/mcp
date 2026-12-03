package handlers

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/e2engine/capabilities/model"
)

func TestRedactEnvironment(t *testing.T) {
	source := &model.Environment{
		Name: "payment",
		Services: []model.EnvironmentService{{
			Target: "https://user:target-secret@example.com/path?token=target-query-secret",
			RequestDefaults: &model.RequestDefaults{
				Headers:  map[string][]string{"Authorization": {"default-header-secret"}},
				Metadata: map[string][]string{"custom-key": {"default-metadata-secret"}},
			},
			Fixtures: []model.Fixture{
				{
					When: model.FixtureWhen{HTTP: &model.HTTPRequestPattern{
						Query:   map[string][]string{"api_key": {"fixture-query-secret"}},
						Headers: map[string][]model.StringMatcher{"X-Custom": {{Operator: model.StringMatchOperatorEquals, Value: "fixture-header-secret"}}},
					}},
					Then: model.FixtureThen{HTTP: &model.HTTPResponse{
						Headers: map[string][]string{"Set-Cookie": {"fixture-response-secret"}},
					}},
				},
				{
					When: model.FixtureWhen{GRPC: &model.GRPCRequestPattern{
						Metadata: map[string][]model.StringMatcher{"authorization": {{Operator: model.StringMatchOperatorEquals, Value: "fixture-grpc-secret"}}},
					}},
					Then: model.FixtureThen{GRPC: &model.GRPCResponse{
						Metadata: map[string][]string{"trailer": {"fixture-trailer-secret"}},
					}},
				},
			},
		}},
	}
	before, err := json.Marshal(source)
	if err != nil {
		t.Fatal(err)
	}

	got := RedactEnvironment(source)
	if got.Name != source.Name || got.Services[0].RequestDefaults.Headers["Authorization"][0] != redacted ||
		got.Services[0].Fixtures[0].When.HTTP.Headers["X-Custom"][0].Value != redacted {
		t.Fatalf("redacted environment has unexpected values: %#v", got)
	}
	assertRedactedOutput(t, before, source, got, []string{
		"target-secret", "target-query-secret",
		"default-header-secret", "default-metadata-secret", "fixture-query-secret",
		"fixture-header-secret", "fixture-response-secret", "fixture-grpc-secret",
		"fixture-trailer-secret",
	})
}

func TestRedactTest(t *testing.T) {
	source := &model.Test{
		Name: "create-payment",
		Request: model.TestRequest{
			HTTP: &model.HTTPRequest{
				URL:     "https://user:url-secret@example.com/path?token=url-query-secret#fragment-secret",
				Query:   map[string][]string{"api_key": {"request-query-secret"}},
				Headers: map[string][]string{"Authorization": {"request-header-secret"}},
			},
			GRPC: &model.GRPCRequest{
				Metadata: map[string][]string{"custom-key": {"request-grpc-secret"}},
			},
		},
		Expect: model.TestExpect{
			HTTP: &model.HTTPResponsePattern{
				Headers: map[string][]model.StringMatcher{"Set-Cookie": {{Operator: model.StringMatchOperatorEquals, Value: "expect-header-secret"}}},
			},
			GRPC: &model.GRPCResponsePattern{
				Metadata: map[string][]model.StringMatcher{"trailer": {{Operator: model.StringMatchOperatorExists}}},
			},
			Calls: []model.ServiceExpectedCalls{{
				HTTP: &model.HTTPRequestPattern{
					Query:   map[string][]string{"token": {"call-query-secret"}},
					Headers: map[string][]model.StringMatcher{"X-Secret": {{Operator: model.StringMatchOperatorEquals, Value: "call-header-secret"}}},
				},
				GRPC: &model.GRPCRequestPattern{
					Metadata: map[string][]model.StringMatcher{"authorization": {{Operator: model.StringMatchOperatorEquals, Value: "call-grpc-secret"}}},
				},
			}},
		},
	}
	before, err := json.Marshal(source)
	if err != nil {
		t.Fatal(err)
	}

	got := RedactTest(source)
	if got.Name != source.Name || got.Request.HTTP.Headers["Authorization"][0] != redacted ||
		got.Expect.Calls[0].GRPC.Metadata["authorization"][0].Value != redacted ||
		got.Expect.GRPC.Metadata["trailer"][0].Value != "" {
		t.Fatalf("redacted test has unexpected values: %#v", got)
	}
	assertRedactedOutput(t, before, source, got, []string{
		"url-secret", "url-query-secret", "fragment-secret", "request-query-secret",
		"request-header-secret", "request-grpc-secret", "expect-header-secret",
		"call-query-secret", "call-header-secret", "call-grpc-secret",
	})
}

func assertRedactedOutput[T any](t *testing.T, before []byte, source, got T, secrets []string) {
	t.Helper()
	after, err := json.Marshal(source)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("redaction mutated the source")
	}
	output, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range secrets {
		if bytes.Contains(output, []byte(secret)) {
			t.Fatalf("redacted output contains %q", secret)
		}
	}
}
