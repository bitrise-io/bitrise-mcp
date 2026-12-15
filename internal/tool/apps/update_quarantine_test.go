package apps

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bitrise-io/bitrise-mcp/v2/internal/bitrise"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/stretchr/testify/assert"
)

func TestUpdateQuarantinedTest_Body(t *testing.T) {
	cases := map[string]struct {
		args     map[string]any
		wantBody string
		wantErr  string
	}{
		"comment only": {
			args:     map[string]any{"comment": "Tracked in JIRA-123"},
			wantBody: `{"comment":"Tracked in JIRA-123"}`,
		},
		"clear_comment removes it": {
			args:     map[string]any{"clear_comment": true},
			wantBody: `{"comment":""}`,
		},
		"empty comment keeps it": {
			args:     map[string]any{"comment": "", "branches": []any{"main"}},
			wantBody: `{"filters":{"branches":["main"]}}`,
		},
		"comment with clear_comment": {
			args:    map[string]any{"comment": "x", "clear_comment": true},
			wantErr: "comment and clear_comment cannot be combined",
		},
		"branches replace, targets kept": {
			args:     map[string]any{"branches": []any{"main", "release/*"}},
			wantBody: `{"filters":{"branches":["main","release/*"]}}`,
		},
		"all branches and all targets clear both": {
			args:     map[string]any{"all_branches": true, "all_targets": true},
			wantBody: `{"filters":{"branches":null,"targets":null}}`,
		},
		"targets only": {
			args:     map[string]any{"targets": []any{"primary"}},
			wantBody: `{"filters":{"targets":["primary"]}}`,
		},
		"all targets only": {
			args:     map[string]any{"all_targets": true},
			wantBody: `{"filters":{"targets":null}}`,
		},
		"null branches are omitted": {
			args:     map[string]any{"comment": "x", "branches": nil},
			wantBody: `{"comment":"x"}`,
		},
		"empty lists are ignored": {
			args:     map[string]any{"comment": "x", "branches": []any{}, "targets": []any{}},
			wantBody: `{"comment":"x"}`,
		},
		"empty branches with all_branches": {
			args:     map[string]any{"branches": []any{}, "all_branches": true},
			wantBody: `{"filters":{"branches":null}}`,
		},
		"empty lists only": {
			args:    map[string]any{"branches": []any{}, "targets": []any{}},
			wantErr: "nothing to update",
		},
		"branches as a JSON-encoded array": {
			args:    map[string]any{"branches": `["main"]`},
			wantErr: "branches is a string: pass a JSON array of strings, not a JSON-encoded string",
		},
		"branches with a number": {
			args:    map[string]any{"branches": []any{"main", 1}},
			wantErr: "branches must be an array of strings",
		},
		"empty target name": {
			args:    map[string]any{"targets": []any{"primary", " "}},
			wantErr: "targets contains an empty value",
		},
		"branches with all_branches": {
			args:    map[string]any{"branches": []any{"main"}, "all_branches": true},
			wantErr: "branches and all_branches cannot be combined",
		},
		"nothing passed": {
			args:    map[string]any{},
			wantErr: "nothing to update",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var gotBody string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPatch, r.Method)
				assert.Equal(t, "/apps/app-1/quarantined-tests/qt-1", r.URL.Path)
				b, _ := io.ReadAll(r.Body)
				gotBody = string(b)
				_, _ = w.Write([]byte(`{"id":"qt-1"}`))
			}))
			defer srv.Close()

			orig := bitrise.APIBaseURL
			bitrise.APIBaseURL = srv.URL
			defer func() { bitrise.APIBaseURL = orig }()

			req := mcp.CallToolRequest{}
			args := map[string]any{"app_slug": "app-1", "quarantined_test_id": "qt-1"}
			for k, v := range tc.args {
				args[k] = v
			}
			req.Params.Arguments = args
			res, err := UpdateQuarantinedTest.Handler(bitrise.ContextWithPAT(context.Background(), "token"), req)
			if !assert.NoError(t, err) {
				return
			}

			if tc.wantErr != "" {
				assert.True(t, res.IsError)
				assert.Contains(t, res.Content[0].(mcp.TextContent).Text, tc.wantErr)
				assert.Empty(t, gotBody, "no request should be sent")
				return
			}
			if !assert.False(t, res.IsError, "tool returned an error: %v", res.Content) {
				return
			}
			var got, want any
			assert.NoError(t, json.Unmarshal([]byte(gotBody), &got))
			assert.NoError(t, json.Unmarshal([]byte(tc.wantBody), &want))
			assert.Equal(t, want, got)
		})
	}
}
