package auth

import (
	"net/http"
	"testing"
)

func TestGetBearerToken(t *testing.T) {
	const sampleJWT = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc3MiOiJjaGlycHktYWNjZXNzIiwic3ViIjoiZGRiNjkyNDItNWUyZC00YmU4LWIzNTYtMDA4MTA5MDA3ZjkyIiwiZXhwIjoxNzk2MDIyOTY1LCJpYXQiOjE3OTYwMjI5NjV9.h-wwOpPrTyC-9O53OxNJ3OMoighPuX_jrSawz5y0bOk"

	tests := []struct {
		name      string
		headerVal string
		hasHeader bool
		wantToken string
		wantErr   bool
	}{
		{
			name:      "valid bearer token",
			headerVal: "Bearer " + sampleJWT,
			hasHeader: true,
			wantToken: sampleJWT,
			wantErr:   false,
		},
		{
			name:      "valid bearer token with extra spaces and surrounding whitespace",
			headerVal: "   Bearer    " + sampleJWT + "   ",
			hasHeader: true,
			wantToken: sampleJWT,
			wantErr:   false,
		},
		{
			name:      "missing authorization header",
			hasHeader: false,
			wantErr:   true,
		},
		{
			name:      "empty authorization header",
			headerVal: "   ",
			hasHeader: true,
			wantErr:   true,
		},
		{
			name:      "missing Bearer prefix",
			headerVal: sampleJWT,
			hasHeader: true,
			wantErr:   true,
		},
		{
			name:      "wrong scheme (Basic)",
			headerVal: "Basic dXNlcjpwYXNz",
			hasHeader: true,
			wantErr:   true,
		},
		{
			name:      "Bearer prefix with no token",
			headerVal: "Bearer   ",
			hasHeader: true,
			wantErr:   true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			headers := http.Header{}
			if tc.hasHeader {
				headers.Set("Authorization", tc.headerVal)
			}

			got, err := GetBearerToken(headers)
			if (err != nil) != tc.wantErr {
				t.Fatalf("GetBearerToken() error = %v, wantErr %v", err, tc.wantErr)
			}
			if got != tc.wantToken {
				t.Errorf("GetBearerToken() got = %q, want %q", got, tc.wantToken)
			}
		})
	}
}
