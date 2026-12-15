package builds

import (
	"context"
	"fmt"
	"net/http"

	"github.com/bitrise-io/bitrise-mcp/v2/internal/bitrise"
	"github.com/mark3labs/mcp-go/mcp"
)

var ListTestCases = bitrise.Tool{
	APIGroups: []string{"builds", "ci-tests", "read-only"},
	Definition: mcp.NewTool("list_build_test_cases",
		mcp.WithDescription("List the test cases of a finished build of a given app as one flat list, sorted and limited across all test suites, with their status, duration and failure message. Use it for questions like the slowest tests of a build or every flaky test; get_build_test_results returns the same test cases nested in their test suites. Each test case carries the path of test suites it is nested in, and the test_suites and test_case_identifier that quarantine_test takes. Requires a plan that includes test reports."),
		mcp.WithString("app_slug",
			mcp.Description("Identifier of the Bitrise app"),
			mcp.Required(),
		),
		mcp.WithString("build_slug",
			mcp.Description("Identifier of the build"),
			mcp.Required(),
		),
		mcp.WithArray("status",
			mcp.WithStringEnumItems([]string{"passed", "failed", "skipped", "error"}),
			mcp.Description("Keep only test cases with these statuses. Use [\"failed\", \"error\"] for every test that needs fixing. A test that failed and then passed on a retry has status passed and flaky true."),
		),
		mcp.WithString("suite",
			mcp.Description("Keep only test cases under the test suite with this exact name, at any nesting level"),
		),
		mcp.WithString("class_name",
			mcp.Description("Keep only test cases with this exact class name"),
		),
		mcp.WithBoolean("flaky",
			mcp.Description("Keep only test cases that are (true) or are not (false) flaky in this build, meaning their retries ended with different statuses"),
		),
		mcp.WithString("sort_by",
			mcp.Description("Sort the test cases. name sorts on the class name and the test name, ignoring case. Ascending status lists error, failed, skipped, then passed. Ties keep the order of the test report."),
			mcp.Enum("duration", "name", "status"),
		),
		mcp.WithString("sort_order",
			mcp.Description("Direction of sort_by. Default: asc"),
			mcp.Enum("asc", "desc"),
		),
		mcp.WithNumber("limit",
			mcp.Description("Maximum number of test cases to return: the first ones in sort_by order, or in test report order without sort_by"),
			mcp.Min(1),
			mcp.Max(1000),
		),
		mcp.WithTitleAnnotation("List Build Test Cases"),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithOpenWorldHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
	),
	Handler: func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		appSlug, err := request.RequireString("app_slug")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		buildSlug, err := request.RequireString("build_slug")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		res, err := bitrise.CallAPI(ctx, bitrise.CallAPIParams{
			Method:  http.MethodGet,
			BaseURL: bitrise.APIBaseURL,
			Path:    fmt.Sprintf("/apps/%s/builds/%s/test-cases", appSlug, buildSlug),
			Params:  testResultsParams(request),
		})
		if err != nil {
			return mcp.NewToolResultErrorFromErr("call api", err), nil
		}
		return mcp.NewToolResultText(res), nil
	},
}
