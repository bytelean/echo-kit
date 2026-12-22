package health

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
)

const checkTimeout = 2 * time.Second

// Handler reports process metrics and returns HTTP 503 if sampling fails.
func (m *Monitor) Handler(c *echo.Context) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), checkTimeout)
	defer cancel()

	status, err := m.Snapshot(ctx)
	if err != nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{"status": "unavailable"})
	}
	return c.JSON(http.StatusOK, status)
}
