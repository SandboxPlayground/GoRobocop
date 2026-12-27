package naming_test

import (
	"strings"
	"testing"

	"github.com/SandboxPlayground/GoRobocop/internal/cop/coptest"
	"github.com/SandboxPlayground/GoRobocop/internal/cop/naming"
)

func TestInitialisms(t *testing.T) {
	tests := []struct {
		name      string
		src       string
		wantCount int
		wantHint  string
	}{
		{"userId variable flagged", "package p\nvar userId int\n", 1, "userID"},
		{"HttpUrl field flagged", "package p\ntype Req struct { HttpUrl string }\n", 1, "HTTPURL"},
		{"parseJsonApi func flagged", "package p\nfunc parseJsonApi(sqlUuid string) {}\n", 2, "parseJSONAPI"},
		{"short decl flagged", "package p\nfunc f() { userId := 1; _ = userId }\n", 1, "userID"},
		{
			"valid initialisms pass",
			"package p\nvar userID, httpURL, apiKey, id string\n" +
				"type HTTPServer struct { JSONBody, SQLQuery, UUID string }\n",
			0,
			"",
		},
		{
			"substrings do NOT false-positive",
			"package p\nvar Valid, Invalid, Identity, Rapid, Solid, Void, IDs, URLs string\n",
			0,
			"",
		},
		{
			"unexported leading lowercase initialisms pass",
			"package p\nfunc httpClient(jsonBody []byte) string { urlPath := \"/\"; return urlPath }\n",
			0,
			"",
		},
		{
			"inline disable suppresses offense",
			"package p\nvar userId int // gorobocop:disable Naming/Initialisms\n",
			0,
			"",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := coptest.Run(t, naming.NewInitialisms(), "sample.go", tc.src)
			if len(got) != tc.wantCount {
				t.Fatalf("got %d offenses (%+v), want %d", len(got), got, tc.wantCount)
			}
			if tc.wantHint != "" && !strings.Contains(got[0].Message, tc.wantHint) {
				t.Errorf("message %q does not contain suggestion %q", got[0].Message, tc.wantHint)
			}
		})
	}
}
