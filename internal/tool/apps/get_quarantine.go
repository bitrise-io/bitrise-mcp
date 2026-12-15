package apps

import (
	"context"
	"fmt"
	"net/http"

	"github.com/bitrise-io/bitrise-mcp/v2/internal/bitrise"
	"github.com/mark3labs/mcp-go/mcp"
)

var GetQuarantinedTest = bitrise.Tool{
	APIGroups: []string{"apps", "ci-tests", "read-only"},
	Definition: mcp.NewTool("get_quarantined_test",
		mcp.WithDescription("Get a test quarantined on an app: the test case it matches, the branches and Workflows or Pipelines it is limited to (empty or null lists mean every branch and every Workflow and Pipeline), the comment, and who quarantined it, when and from where. Its test_suite_name is what quarantine_test calls test_suites."),
		mcp.WithString("app_slug",
			mcp.Description("Identifier of the Bitrise app"),
			mcp.Required(),
		),
		mcp.WithString("quarantined_test_id",
			mcp.Description("ID of the quarantined test, as list_quarantined_tests returns it"),
			mcp.Required(),
		),
		mcp.WithTitleAnnotation("Get Quarantined Test"),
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
		id, err := request.RequireString("quarantined_test_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		res, err := bitrise.CallAPI(ctx, bitrise.CallAPIParams{
			Method:  http.MethodGet,
			BaseURL: bitrise.APIBaseURL,
			Path:    fmt.Sprintf("/apps/%s/quarantined-tests/%s", appSlug, id),
		})
		if err != nil {
			return mcp.NewToolResultErrorFromErr("call api", err), nil
		}
		return mcp.NewToolResultText(res), nil
	},
}
