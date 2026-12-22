package health

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/labstack/echo/v5"
)

// TestProcessHealth checks that the endpoint reports process metrics and the configured version.
func TestProcessHealth(t *testing.T) {
	for _, test := range []struct {
		name    string
		version string
		want    string
	}{
		{name: "configured version", version: "v1.2.3", want: "v1.2.3"},
		{name: "default version", want: "dev"},
	} {
		t.Run(test.name, func(t *testing.T) {
			e := echo.New()
			e.GET("/health", New("example", test.version).Handler)

			res := httptest.NewRecorder()
			e.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/health", nil))

			var status Status
			if err := json.Unmarshal(res.Body.Bytes(), &status); err != nil {
				t.Fatal(err)
			}
			if res.Code != http.StatusOK || status.Name != "example" || status.PID != os.Getpid() ||
				status.Status != "running" || status.Version != test.want || status.MemoryBytes == 0 || status.StartedAt.IsZero() {
				t.Fatalf("unexpected process health: HTTP %d, %+v", res.Code, status)
			}
		})
	}
}
