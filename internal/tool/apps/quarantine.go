package apps

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/bitrise-io/bitrise-mcp/v2/internal/bitrise"
	"github.com/mark3labs/mcp-go/mcp"
)

var QuarantineTest = bitrise.Tool{
	APIGroups: []string{"apps", "ci-tests"},
	Definition: mcp.NewTool("quarantine_test",
		mcp.WithDescription("Quarantine a test of an app, so it is excluded from the test runs of the app's builds and a flaky test does not fail them. "+
			"A quarantine matches a test case by its exact test suites, name and class name, or by its identifier when the test report gives one. "+
			"Take the values from list_build_test_cases for a build the test ran in (insights_list_flaky_tests does not give them): its name, class_name, test_suites (not suite_path, which can differ) and test_case_identifier, and pass that build as build_slug. "+
			"The quarantine applies to every branch and every Workflow and Pipeline unless branches or targets narrow it. "+
			"If the test is already quarantined, the call fails and the error contains the existing quarantine; change its scope with update_quarantined_test instead. "+
			"Requires permission to run builds on the app and a plan that includes test quarantine."),
		mcp.WithString("app_slug",
			mcp.Description("Identifier of the Bitrise app"),
			mcp.Required(),
		),
		mcp.WithString("test_case_name",
			mcp.Description("Name of the test case, as the name field of list_build_test_cases gives it"),
			mcp.Required(),
		),
		mcp.WithArray("test_suites",
			mcp.WithStringItems(),
			mcp.Description("Names of the test suites the test case belongs to, outermost first, as the test_suites field of list_build_test_cases gives them. A test case without test suites cannot be quarantined"),
			mcp.Required(),
		),
		mcp.WithString("class_name",
			mcp.Description("Class name of the test case. Pass it whenever list_build_test_cases gives one: the quarantine only matches a test case with exactly these values"),
		),
		mcp.WithString("test_case_identifier",
			mcp.Description("Identifier of the test case. Pass it whenever list_build_test_cases gives one: a quarantine with an identifier matches the test case by its identifier"),
		),
		mcp.WithString("build_slug",
			mcp.Description("Identifier of a build of the app the test ran in, recorded as where the test was quarantined from. Without it, the test is recorded as quarantined from the API"),
		),
		mcp.WithString("comment",
			mcp.Description("Why the test is quarantined"),
		),
		mcp.WithArray("branches",
			mcp.WithStringItems(),
			mcp.Description("Quarantine the test only on these branches. '*' is a wildcard: release/* matches every release branch"),
		),
		mcp.WithArray("targets",
			mcp.WithStringItems(),
			mcp.Description("Quarantine the test only in these Workflows or Pipelines. '*' is a wildcard"),
		),
		mcp.WithTitleAnnotation("Quarantine Test"),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithOpenWorldHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(false),
	),
	Handler: func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		appSlug, err := request.RequireString("app_slug")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		name, err := request.RequireString("test_case_name")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		if strings.TrimSpace(name) == "" {
			return mcp.NewToolResultError("test_case_name is empty"), nil
		}
		suites, err := stringListArg(request, "test_suites", false)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		if len(suites) == 0 {
			return mcp.NewToolResultError("test_suites is empty: a test case without test suites cannot be quarantined"), nil
		}

		body := map[string]any{
			"test_case_name":  name,
			"test_suite_name": suites,
		}
		for _, key := range []string{"class_name", "test_case_identifier", "build_slug", "comment"} {
			if v := request.GetString(key, ""); v != "" {
				body[key] = v
			}
		}
		branches, err := stringListArg(request, "branches", true)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		targets, err := stringListArg(request, "targets", true)
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		if len(branches) > 0 || len(targets) > 0 {
			body["filters"] = map[string]any{"branches": branches, "targets": targets}
		}

		res, err := bitrise.CallAPI(ctx, bitrise.CallAPIParams{
			Method:  http.MethodPost,
			BaseURL: bitrise.APIBaseURL,
			Path:    fmt.Sprintf("/apps/%s/quarantined-tests", appSlug),
			Body:    body,
		})
		if err != nil {
			return mcp.NewToolResultErrorFromErr("call api", err), nil
		}
		return mcp.NewToolResultText(res), nil
	},
}

// stringListArg reads an optional array of strings; a missing or null value
// is an empty list. A value of another type, such as an array sent as a
// JSON-encoded string, is an error rather than ignored, because dropping a
// branch or target list would widen the quarantine. So is an empty item when
// rejectEmpty is set: an empty branch or target never matches, while a test
// report can have a test suite without a name.
func stringListArg(request mcp.CallToolRequest, key string, rejectEmpty bool) ([]string, error) {
	v := request.GetArguments()[key]
	if v == nil {
		return nil, nil
	}
	if _, ok := v.(string); ok {
		return nil, fmt.Errorf("%s is a string: pass a JSON array of strings, not a JSON-encoded string", key)
	}
	items, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("%s must be an array of strings", key)
	}
	list := make([]string, 0, len(items))
	for _, item := range items {
		s, ok := item.(string)
		if !ok {
			return nil, fmt.Errorf("%s must be an array of strings", key)
		}
		if rejectEmpty && strings.TrimSpace(s) == "" {
			return nil, fmt.Errorf("%s contains an empty value", key)
		}
		list = append(list, s)
	}
	return list, nil
}
