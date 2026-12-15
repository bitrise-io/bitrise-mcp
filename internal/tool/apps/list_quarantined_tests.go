package apps

import (
	"context"
	"fmt"
	"net/http"

	"github.com/bitrise-io/bitrise-mcp/v2/internal/bitrise"
	"github.com/mark3labs/mcp-go/mcp"
)

var ListQuarantinedTests = bitrise.Tool{
	APIGroups: []string{"apps", "ci-tests", "read-only"},
	Definition: mcp.NewTool("list_quarantined_tests",
		mcp.WithDescription("List the tests quarantined on an app, oldest first. Quarantined tests are excluded from the test runs of the builds the quarantine applies to, so a flaky test does not fail them. Each quarantined test lists the branches and Workflows or Pipelines it is limited to; empty or null lists mean every branch and every Workflow and Pipeline. Its test_suite_name is what quarantine_test calls test_suites."),
		mcp.WithString("app_slug",
			mcp.Description("Identifier of the Bitrise app"),
			mcp.Required(),
		),
		mcp.WithTitleAnnotation("List Quarantined Tests"),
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

		res, err := bitrise.CallAPI(ctx, bitrise.CallAPIParams{
			Method:  http.MethodGet,
			BaseURL: bitrise.APIBaseURL,
			Path:    fmt.Sprintf("/apps/%s/quarantined-tests", appSlug),
		})
		if err != nil {
			return mcp.NewToolResultErrorFromErr("call api", err), nil
		}
		return mcp.NewToolResultText(res), nil
	},
}
