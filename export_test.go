package sscli

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOptVersion(t *testing.T) {
	// Version 0 (latest) must be sent as null: the API rejects Version: 0 with 422.
	if v := optVersion(0); !v.IsSet() || !v.IsNull() {
		t.Errorf("optVersion(0) = %+v, want set to null", v)
	}
	if v := optVersion(3); !v.IsSet() || v.IsNull() || v.Value != 3 {
		t.Errorf("optVersion(3) = %+v, want value 3", v)
	}
}

func TestParseNameParam(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		wantName   string
		wantVer    int
		wantJSON   bool
		wantPrefix string
		wantErr    bool
	}{
		{
			name:       "name only",
			input:      "foo",
			wantName:   "foo",
			wantVer:    0,
			wantJSON:   false,
			wantPrefix: "",
		},
		{
			name:       "name with version",
			input:      "foo:1",
			wantName:   "foo",
			wantVer:    1,
			wantJSON:   false,
			wantPrefix: "",
		},
		{
			name:       "name with empty version",
			input:      "foo:",
			wantName:   "foo",
			wantVer:    0,
			wantJSON:   false,
			wantPrefix: "",
		},
		{
			name:       "name with version and json",
			input:      "foo:2:json",
			wantName:   "foo",
			wantVer:    2,
			wantJSON:   true,
			wantPrefix: "",
		},
		{
			name:       "name with empty version and json",
			input:      "foo::json",
			wantName:   "foo",
			wantVer:    0,
			wantJSON:   true,
			wantPrefix: "",
		},
		{
			name:       "name with version, json and prefix",
			input:      "foo:3:json:DB_",
			wantName:   "foo",
			wantVer:    3,
			wantJSON:   true,
			wantPrefix: "DB_",
		},
		{
			name:       "name with empty version, json and prefix",
			input:      "foo::json:MYAPP_",
			wantName:   "foo",
			wantVer:    0,
			wantJSON:   true,
			wantPrefix: "MYAPP_",
		},
		{
			name:       "non-json third part",
			input:      "foo:1:notjson",
			wantName:   "foo",
			wantVer:    1,
			wantJSON:   false,
			wantPrefix: "",
		},
		{
			name:    "invalid version",
			input:   "foo:abc",
			wantErr: true,
		},
		{
			name:    "invalid version with json",
			input:   "foo:abc:json",
			wantErr: true,
		},
		{
			name:    "too many colons",
			input:   "foo:1:json:prefix:extra",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name, ver, isJSON, prefix, err := parseNameParam(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Errorf("parseNameParam(%q) expected error, got nil", tt.input)
				}
				return
			}
			if err != nil {
				t.Errorf("parseNameParam(%q) unexpected error: %v", tt.input, err)
				return
			}
			if name != tt.wantName {
				t.Errorf("parseNameParam(%q) name = %q, want %q", tt.input, name, tt.wantName)
			}
			if ver != tt.wantVer {
				t.Errorf("parseNameParam(%q) version = %d, want %d", tt.input, ver, tt.wantVer)
			}
			if isJSON != tt.wantJSON {
				t.Errorf("parseNameParam(%q) isJSON = %v, want %v", tt.input, isJSON, tt.wantJSON)
			}
			if prefix != tt.wantPrefix {
				t.Errorf("parseNameParam(%q) prefix = %q, want %q", tt.input, prefix, tt.wantPrefix)
			}
		})
	}
}

// TestUnveilRequestVersion checks the wire format of the Version field:
// the API rejects 0, so the latest version must be requested with null.
func TestUnveilRequestVersion(t *testing.T) {
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"is_ok":true,"Secret":{"Name":"foo","Version":3,"Value":"bar"}}`)
	}))
	defer srv.Close()
	t.Setenv("SAKURA_ENDPOINTS_SECRETMANAGER", srv.URL)
	t.Setenv("SAKURA_ACCESS_TOKEN", "dummy")
	t.Setenv("SAKURA_ACCESS_TOKEN_SECRET", "dummy")

	client, err := newSMClient()
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		version int
		want    string
	}{
		{0, `{"Secret":{"Name":"foo","Version":null}}`},
		{3, `{"Secret":{"Name":"foo","Version":3}}`},
	} {
		res, err := unveil(t.Context(), client, "test-vault", "foo", optVersion(tt.version))
		if err != nil {
			t.Fatalf("unveil(version=%d): %v", tt.version, err)
		}
		if res.Value != "bar" {
			t.Errorf("unveil(version=%d) value = %q, want %q", tt.version, res.Value, "bar")
		}
		if body != tt.want {
			t.Errorf("unveil(version=%d) request body = %s, want %s", tt.version, body, tt.want)
		}
	}
}
