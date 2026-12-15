package apps

import (
	"context"
	"fmt"
	"net/http"

	"github.com/bitrise-io/bitrise-mcp/v2/internal/bitrise"
	"github.com/mark3labs/mcp-go/mcp"
)

var UpdateQuarantinedTest = bitrise.Tool{
	APIGroups: []string{"apps", "ci-tests"},
	Definition: mcp.NewTool("update_quarantined_test",
		mcp.WithDescription("Change the comment or scope of a test quarantined on an app. Only what you pass changes: branches replaces the branches but keeps the targets and the comment. "+
			"all_branches and all_targets remove the branch or target limit, so the quarantine applies to every branch or every Workflow and Pipeline; clear_comment removes the comment. "+
			"Requires permission to run builds on the app and a plan that includes test quarantine."),
		mcp.WithString("app_slug",
			mcp.Description("Identifier of the Bitrise app"),
			mcp.Required(),
		),
		mcp.WithString("quarantined_test_id",
			mcp.Description("ID of the quarantined test, as list_quarantined_tests returns it"),
			mcp.Required(),
		),
		mcp.WithString("comment",
			mcp.Description("Why the test is quarantined, replacing the current comment. Omit it to keep the comment"),
		),
		mcp.WithBoolean("clear_comment",
			mcp.Description("Remove the comment. Cannot be combined with comment"),
		),
		mcp.WithArray("branches",
			mcp.WithStringItems(),
			mcp.Description("Quarantine the test only on these branches, replacing the current ones. '*' is a wildcard: release/* matches every release branch. Omit it to keep the branches; use all_branches to remove the branch limit"),
		),
		mcp.WithArray("targets",
			mcp.WithStringItems(),
			mcp.Description("Quarantine the test only in these Workflows or Pipelines, replacing the current ones. '*' is a wildcard. Omit it to keep the targets; use all_targets to remove the target limit"),
		),
		mcp.WithBoolean("all_branches",
			mcp.Description("Quarantine the test on every branch. Cannot be combined with branches"),
		),
		mcp.WithBoolean("all_targets",
			mcp.Description("Quarantine the test in every Workflow and Pipeline. Cannot be combined with targets"),
		),
		mcp.WithTitleAnnotation("Update Quarantined Test"),
		mcp.WithReadOnlyHintAnnotation(false),
		mcp.WithDestructiveHintAnnotation(true),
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

		body := map[string]any{}
		// Clients often fill optional strings with "", so only clear_comment
		// removes the comment.
		comment := request.GetString("comment", "")
		clearComment := request.GetBool("clear_comment", false)
		switch {
		case comment != "" && clearComment:
			return mcp.NewToolResultError("comment and clear_comment cannot be combined"), nil
		case comment != "":
			body["comment"] = comment
		case clearComment:
			body["comment"] = ""
		}
		filters := map[string]any{}
		for _, f := range []struct{ list, all string }{{"branches", "all_branches"}, {"targets", "all_targets"}} {
			list, listPassed, err := stringListArg(request, f.list)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			all := request.GetBool(f.all, false)
			switch {
			case listPassed && len(list) == 0:
				return mcp.NewToolResultError(fmt.Sprintf("%s is empty: omit it to keep the current %s, or pass %s to remove the limit", f.list, f.list, f.all)), nil
			case len(list) > 0 && all:
				return mcp.NewToolResultError(fmt.Sprintf("%s and %s cannot be combined", f.list, f.all)), nil
			case len(list) > 0:
				filters[f.list] = list
			case all:
				// The API clears a filter sent as null.
				filters[f.list] = nil
			}
		}
		if len(filters) > 0 {
			body["filters"] = filters
		}
		if len(body) == 0 {
			return mcp.NewToolResultError("nothing to update: pass comment, clear_comment, branches, targets, all_branches or all_targets"), nil
		}

		res, err := bitrise.CallAPI(ctx, bitrise.CallAPIParams{
			Method:  http.MethodPatch,
			BaseURL: bitrise.APIBaseURL,
			Path:    fmt.Sprintf("/apps/%s/quarantined-tests/%s", appSlug, id),
			Body:    body,
		})
		if err != nil {
			return mcp.NewToolResultErrorFromErr("call api", err), nil
		}
		return mcp.NewToolResultText(res), nil
	},
}
