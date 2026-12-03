package handlers

import (
	"context"
	"net/url"

	"github.com/e2engine/capabilities/model"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const redacted = "[REDACTED]"

type redactionHandler[In, Out any] struct {
	next   Handler[In, Out]
	redact func(Out) Out
}

// WithRedaction removes sensitive values from a tool's successful output.
func WithRedaction[In, Out any](next Handler[In, Out], redact func(Out) Out) Handler[In, Out] {
	return &redactionHandler[In, Out]{next: next, redact: redact}
}

func (h *redactionHandler[In, Out]) Handle(
	ctx context.Context,
	request *mcp.CallToolRequest,
	input In,
) (*mcp.CallToolResult, Out, error) {
	result, output, err := h.next.Handle(ctx, request, input)
	if err != nil {
		return result, output, err
	}
	return result, h.redact(output), nil
}

// RedactEnvironment returns a redacted view without modifying the source.
func RedactEnvironment(src *model.Environment) *model.Environment {
	if src == nil {
		return nil
	}
	result := *src
	if src.Services != nil {
		result.Services = make([]model.EnvironmentService, len(src.Services))
		for i, service := range src.Services {
			result.Services[i] = service
			result.Services[i].Target = redactURL(service.Target)
			if service.RequestDefaults != nil {
				defaults := *service.RequestDefaults
				defaults.Headers = redactStrings(defaults.Headers)
				defaults.Metadata = redactStrings(defaults.Metadata)
				result.Services[i].RequestDefaults = &defaults
			}
			if service.Fixtures != nil {
				result.Services[i].Fixtures = make([]model.Fixture, len(service.Fixtures))
				for j, fixture := range service.Fixtures {
					result.Services[i].Fixtures[j] = fixture
					result.Services[i].Fixtures[j].When.HTTP = redactHTTPRequestPattern(fixture.When.HTTP)
					result.Services[i].Fixtures[j].When.GRPC = redactGRPCRequestPattern(fixture.When.GRPC)
					result.Services[i].Fixtures[j].Then.HTTP = redactHTTPResponse(fixture.Then.HTTP)
					result.Services[i].Fixtures[j].Then.GRPC = redactGRPCResponse(fixture.Then.GRPC)
				}
			}
		}
	}
	return &result
}

// RedactTest returns a redacted view without modifying the source.
func RedactTest(src *model.Test) *model.Test {
	if src == nil {
		return nil
	}
	result := *src
	if src.Request.HTTP != nil {
		request := *src.Request.HTTP
		request.URL = redactURL(request.URL)
		request.Query = redactStrings(request.Query)
		request.Headers = redactStrings(request.Headers)
		result.Request.HTTP = &request
	}
	if src.Request.GRPC != nil {
		request := *src.Request.GRPC
		request.Metadata = redactStrings(request.Metadata)
		result.Request.GRPC = &request
	}
	if src.Expect.HTTP != nil {
		expect := *src.Expect.HTTP
		expect.Headers = redactMatchers(expect.Headers)
		result.Expect.HTTP = &expect
	}
	if src.Expect.GRPC != nil {
		expect := *src.Expect.GRPC
		expect.Metadata = redactMatchers(expect.Metadata)
		result.Expect.GRPC = &expect
	}
	if src.Expect.Calls != nil {
		result.Expect.Calls = make([]model.ServiceExpectedCalls, len(src.Expect.Calls))
		for i, call := range src.Expect.Calls {
			result.Expect.Calls[i] = call
			result.Expect.Calls[i].HTTP = redactHTTPRequestPattern(call.HTTP)
			result.Expect.Calls[i].GRPC = redactGRPCRequestPattern(call.GRPC)
		}
	}
	return &result
}

func redactHTTPRequestPattern(src *model.HTTPRequestPattern) *model.HTTPRequestPattern {
	if src == nil {
		return nil
	}
	result := *src
	result.Query = redactStrings(src.Query)
	result.Headers = redactMatchers(src.Headers)
	return &result
}

func redactGRPCRequestPattern(src *model.GRPCRequestPattern) *model.GRPCRequestPattern {
	if src == nil {
		return nil
	}
	result := *src
	result.Metadata = redactMatchers(src.Metadata)
	return &result
}

func redactHTTPResponse(src *model.HTTPResponse) *model.HTTPResponse {
	if src == nil {
		return nil
	}
	result := *src
	result.Headers = redactStrings(src.Headers)
	return &result
}

func redactGRPCResponse(src *model.GRPCResponse) *model.GRPCResponse {
	if src == nil {
		return nil
	}
	result := *src
	result.Metadata = redactStrings(src.Metadata)
	return &result
}

func redactStrings(src map[string][]string) map[string][]string {
	if src == nil {
		return nil
	}
	result := make(map[string][]string, len(src))
	for key, values := range src {
		if values == nil {
			result[key] = nil
			continue
		}
		masked := make([]string, len(values))
		for i := range masked {
			masked[i] = redacted
		}
		result[key] = masked
	}
	return result
}

func redactMatchers(src map[string][]model.StringMatcher) map[string][]model.StringMatcher {
	if src == nil {
		return nil
	}
	result := make(map[string][]model.StringMatcher, len(src))
	for key, values := range src {
		if values == nil {
			result[key] = nil
			continue
		}
		masked := make([]model.StringMatcher, len(values))
		for i, value := range values {
			masked[i] = value
			if value.Value != "" {
				masked[i].Value = redacted
			}
		}
		result[key] = masked
	}
	return result
}

func redactURL(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return redacted
	}
	parsed.User = nil
	parsed.Fragment = ""
	if parsed.RawQuery != "" {
		query, err := url.ParseQuery(parsed.RawQuery)
		if err != nil {
			parsed.RawQuery = ""
		} else {
			for key, values := range query {
				for i := range values {
					values[i] = redacted
				}
				query[key] = values
			}
			parsed.RawQuery = query.Encode()
		}
	}
	return parsed.String()
}
