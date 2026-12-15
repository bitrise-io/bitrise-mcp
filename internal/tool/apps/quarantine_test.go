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

func TestQuarantineTest_Body(t *testing.T) {
	required := map[string]any{"test_case_name": "testScore", "test_suites": []any{"AppTests", "BullsEyeTests"}}
	cases := map[string]struct {
		args     map[string]any
		status   int
		response string
		wantBody string
		wantErr  string
	}{
		"required fields only": {
			args:     map[string]any{},
			wantBody: `{"test_case_name":"testScore","test_suite_name":["AppTests","BullsEyeTests"]}`,
		},
		"empty optional values are left out": {
			args:     map[string]any{"class_name": "", "test_case_identifier": "", "build_slug": "", "comment": "", "branches": []any{}, "targets": []any{}},
			wantBody: `{"test_case_name":"testScore","test_suite_name":["AppTests","BullsEyeTests"]}`,
		},
		"every field": {
			args: map[string]any{
				"class_name":           "BullsEyeTests",
				"test_case_identifier": "BullsEyeTests/testScore()",
				"build_slug":           "build-1",
				"comment":              "Flaky on CI",
				"branches":             []any{"main", "release/*"},
				"targets":              []any{"primary"},
			},
			wantBody: `{
				"test_case_name":"testScore","test_suite_name":["AppTests","BullsEyeTests"],
				"class_name":"BullsEyeTests","test_case_identifier":"BullsEyeTests/testScore()",
				"build_slug":"build-1","comment":"Flaky on CI",
				"filters":{"branches":["main","release/*"],"targets":["primary"]}
			}`,
		},
		"branches only": {
			args:     map[string]any{"branches": []any{"main"}},
			wantBody: `{"test_case_name":"testScore","test_suite_name":["AppTests","BullsEyeTests"],"filters":{"branches":["main"],"targets":null}}`,
		},
		"targets only": {
			args:     map[string]any{"targets": []any{"primary"}},
			wantBody: `{"test_case_name":"testScore","test_suite_name":["AppTests","BullsEyeTests"],"filters":{"branches":null,"targets":["primary"]}}`,
		},
		"null branches are omitted": {
			args:     map[string]any{"branches": nil},
			wantBody: `{"test_case_name":"testScore","test_suite_name":["AppTests","BullsEyeTests"]}`,
		},
		"no test suites": {
			args:    map[string]any{"test_suites": []any{}},
			wantErr: "a test case without test suites cannot be quarantined",
		},
		"null test suites": {
			args:    map[string]any{"test_suites": nil},
			wantErr: "a test case without test suites cannot be quarantined",
		},
		"unnamed test suite": {
			args:     map[string]any{"test_suites": []any{"", "LoginTests"}},
			wantBody: `{"test_case_name":"testScore","test_suite_name":["","LoginTests"]}`,
		},
		"test suites as a JSON-encoded array": {
			args:    map[string]any{"test_suites": `["AppTests"]`},
			wantErr: "test_suites is a string: pass a JSON array of strings",
		},
		"test suites with a number": {
			args:    map[string]any{"test_suites": []any{"AppTests", 1}},
			wantErr: "test_suites must be an array of strings",
		},
		"empty test case name": {
			args:    map[string]any{"test_case_name": " "},
			wantErr: "test_case_name is empty",
		},
		"branches as a string": {
			args:    map[string]any{"branches": "main"},
			wantErr: "branches is a string: pass a JSON array of strings",
		},
		"branches as a JSON-encoded array": {
			args:    map[string]any{"branches": `["main"]`},
			wantErr: "branches is a string: pass a JSON array of strings",
		},
		"targets as an object": {
			args:    map[string]any{"targets": map[string]any{"name": "primary"}},
			wantErr: "targets must be an array of strings",
		},
		"empty branch name": {
			args:    map[string]any{"branches": []any{""}},
			wantErr: "branches contains an empty value",
		},
		"already quarantined": {
			status:   http.StatusConflict,
			response: `{"error_msg":"already quarantined","quarantined_test":{"id":"qt-existing"}}`,
			wantBody: `{"test_case_name":"testScore","test_suite_name":["AppTests","BullsEyeTests"]}`,
			wantErr:  "qt-existing",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var gotBody string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/apps/app-1/quarantined-tests", r.URL.Path)
				b, _ := io.ReadAll(r.Body)
				gotBody = string(b)
				status, response := http.StatusCreated, `{"id":"qt-1"}`
				if tc.status != 0 {
					status, response = tc.status, tc.response
				}
				w.WriteHeader(status)
				_, _ = w.Write([]byte(response))
			}))
			defer srv.Close()

			orig := bitrise.APIBaseURL
			bitrise.APIBaseURL = srv.URL
			defer func() { bitrise.APIBaseURL = orig }()

			args := map[string]any{"app_slug": "app-1"}
			for k, v := range required {
				args[k] = v
			}
			for k, v := range tc.args {
				args[k] = v
			}
			req := mcp.CallToolRequest{}
			req.Params.Arguments = args
			res, err := QuarantineTest.Handler(bitrise.ContextWithPAT(context.Background(), "token"), req)
			if !assert.NoError(t, err) {
				return
			}

			if tc.wantErr != "" {
				assert.True(t, res.IsError)
				assert.Contains(t, res.Content[0].(mcp.TextContent).Text, tc.wantErr)
				if tc.wantBody == "" {
					assert.Empty(t, gotBody, "no request should be sent")
					return
				}
			} else if !assert.False(t, res.IsError, "tool returned an error: %v", res.Content) {
				return
			}
			var got, want any
			assert.NoError(t, json.Unmarshal([]byte(gotBody), &got))
			assert.NoError(t, json.Unmarshal([]byte(tc.wantBody), &want))
			assert.Equal(t, want, got)
		})
	}
}
