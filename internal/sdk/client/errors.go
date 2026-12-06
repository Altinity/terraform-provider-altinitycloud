package client

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Yamashou/gqlgenc/clientv2"
	"github.com/vektah/gqlparser/v2/ast"
)

type GraphQLError struct {
	Message    string
	Path       []interface{} // GraphQL path elements are strings or list indices (ints)
	Extensions map[string]interface{}
}

func (e GraphQLError) Error() string {
	return fmt.Sprintf("GraphQL Error: %s", e.Message)
}

// ClientError is the projection of clientv2.ErrorResponse the helpers below work
// on, so nothing outside this file depends on the SDK's error shape.
type ClientError struct {
	NetworkError  *clientv2.HTTPError
	GraphqlErrors []GraphQLError
}

// ParseError resolves the typed error clientv2 returns. Transport failures never
// reach a response, so clientv2 wraps them plainly and there is nothing to read;
// those are reported as an error rather than an empty ClientError.
func ParseError(err error) (*ClientError, error) {
	if err == nil {
		return nil, nil
	}

	var errResp *clientv2.ErrorResponse
	if !errors.As(err, &errResp) {
		return nil, fmt.Errorf("not a GraphQL error response: %w", err)
	}

	parsed := &ClientError{NetworkError: errResp.NetworkError}
	if errResp.GqlErrors != nil {
		for _, gqlErr := range *errResp.GqlErrors {
			if gqlErr == nil {
				continue
			}
			parsed.GraphqlErrors = append(parsed.GraphqlErrors, GraphQLError{
				Message:    gqlErr.Message,
				Path:       pathElements(gqlErr.Path),
				Extensions: gqlErr.Extensions,
			})
		}
	}

	return parsed, nil
}

// pathElements flattens ast.PathName and ast.PathIndex to the plain string and int
// that errorPrefix type-asserts on.
func pathElements(path ast.Path) []interface{} {
	var elements []interface{}
	for _, element := range path {
		switch v := element.(type) {
		case ast.PathName:
			elements = append(elements, string(v))
		case ast.PathIndex:
			elements = append(elements, int(v))
		default:
			elements = append(elements, element)
		}
	}

	return elements
}

func IsNotFoundError(err error) (bool, error) {
	parsedError, parseErr := ParseError(err)
	if parseErr != nil {
		return false, parseErr
	}
	if parsedError == nil {
		return false, nil
	}

	for _, gqlError := range parsedError.GraphqlErrors {
		if code, ok := gqlError.Extensions["code"]; ok && code == "NOT_FOUND" {
			return true, nil
		}
	}

	return false, nil
}

type errorMapping struct {
	Message         string // exact match on GraphQLError.Message
	FriendlyMessage string // user-friendly message with %s for resource name
}

var knownErrors = []errorMapping{
	{Message: "conflict", FriendlyMessage: "environment '%s' already exists"},
	{Message: "Invalid API token", FriendlyMessage: "invalid API token, please verify your credentials. You can get an Anywhere API token at https://acm.altinity.cloud/account"},
	{Message: "hosted env management not enabled", FriendlyMessage: "Altinity-hosted environments are not enabled for your account, ask Altinity support to enable them"},
}

// FormatError falls back to the parsed GraphQL messages rather than the raw JSON string.
func FormatError(err error, resourceName string) string {
	// ParseError reports (nil, nil) for a nil error, which every path below dereferences.
	if err == nil {
		return ""
	}

	parsedError, parseErr := ParseError(err)
	if parseErr != nil {
		return err.Error()
	}

	for _, gqlError := range parsedError.GraphqlErrors {
		for _, mapping := range knownErrors {
			if gqlError.Message == mapping.Message {
				if strings.Contains(mapping.FriendlyMessage, "%s") {
					return fmt.Sprintf(mapping.FriendlyMessage, resourceName)
				}
				return mapping.FriendlyMessage
			}
		}
	}

	var messages []string
	for _, gqlError := range parsedError.GraphqlErrors {
		prefix := errorPrefix(gqlError)
		messages = append(messages, fmt.Sprintf("%s: %s", prefix, gqlError.Message))
	}
	if len(messages) > 0 {
		return strings.Join(messages, "\n")
	}

	if parsedError.NetworkError != nil {
		return formatNetworkError(parsedError.NetworkError)
	}

	return err.Error()
}

// errorPrefix infers "Validation Error" from a mutation path when there is no extensions code.
func errorPrefix(gqlError GraphQLError) string {
	if code, ok := gqlError.Extensions["code"]; ok {
		switch code {
		case "NOT_FOUND":
			return "Not Found"
		case "CONFLICT":
			return "Conflict"
		case "FORBIDDEN":
			return "Forbidden"
		case "UNAUTHORIZED":
			return "Unauthorized"
		default:
			return fmt.Sprintf("%v", code)
		}
	}

	for _, p := range gqlError.Path {
		s, ok := p.(string)
		if !ok {
			continue
		}
		lp := strings.ToLower(s)
		if strings.HasPrefix(lp, "create") || strings.HasPrefix(lp, "update") || strings.HasPrefix(lp, "delete") {
			return "Validation Error"
		}
	}

	return "Error"
}

func formatNetworkError(networkError *clientv2.HTTPError) string {
	if networkError.Message == "" {
		return fmt.Sprintf("Network error: HTTP %d", networkError.Code)
	}

	return fmt.Sprintf("Network error: %s", networkError.Message)
}

// A request that got no answer, or a 5xx, may still have been applied; a GraphQL error or a 4xx means it was refused.
func MayHaveApplied(err error) bool {
	if err == nil {
		return false
	}
	parsed, parseErr := ParseError(err)
	if parseErr != nil {
		return true
	}
	return len(parsed.GraphqlErrors) == 0 && (parsed.NetworkError == nil || parsed.NetworkError.Code >= 500)
}

func IsActiveClustersError(err error) (bool, error) {
	parsedError, parseErr := ParseError(err)
	if parseErr != nil {
		return false, parseErr
	}
	if parsedError == nil {
		return false, nil
	}

	for _, gqlError := range parsedError.GraphqlErrors {
		code, ok := gqlError.Extensions["code"]
		if ok && code == "CONFLICT" && strings.Contains(gqlError.Message, "forceDestroyClusters=true") {
			return true, nil
		}
	}

	return false, nil
}
