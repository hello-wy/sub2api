package admin

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestDashboardConsumptionRevenueCacheAndFailure(t *testing.T) {
	dashboardConsumptionRevenueCache = newSnapshotCache(30 * time.Second)
	t.Cleanup(func() { dashboardConsumptionRevenueCache = newSnapshotCache(30 * time.Second) })
	h := NewDashboardHandler(nil, nil)
	require.Nil(t, h.todayConsumptionRevenue(context.Background()))
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() {
		mock.ExpectClose()
		require.NoError(t, db.Close())
	})
	h.SetBusinessAnalyticsService(service.NewBusinessAnalyticsService(db))
	router := gin.New()
	router.GET("/consumption-revenue", h.GetTodayConsumptionRevenue)
	start := timezone.Today()
	mock.ExpectQuery("WITH day_usage").WithArgs(start, start.AddDate(0, 0, 1)).WillReturnError(errors.New("database unavailable"))
	failed := httptest.NewRecorder()
	router.ServeHTTP(failed, httptest.NewRequest(http.MethodGet, "/consumption-revenue", nil))
	require.Equal(t, http.StatusServiceUnavailable, failed.Code)
	// Failure must not cache a fake zero or poison the next successful response.
	mock.ExpectQuery("WITH day_usage").WithArgs(start, start.AddDate(0, 0, 1)).WillReturnRows(sqlmock.NewRows([]string{"balance", "subscription", "unpriced"}).AddRow("12.5", "7.5", "2"))
	retried := httptest.NewRecorder()
	router.ServeHTTP(retried, httptest.NewRequest(http.MethodGet, "/consumption-revenue", nil))
	require.Equal(t, http.StatusOK, retried.Code)
	require.Contains(t, retried.Body.String(), `"total_cny":"20"`)
	value := h.todayConsumptionRevenue(context.Background())
	require.NotNil(t, value)
	require.Equal(t, "20", value.TotalCNY.String())
	require.Same(t, value, h.todayConsumptionRevenue(context.Background()))
	encoded, err := json.Marshal(dashboardSnapshotV2Stats{TodayConsumptionRevenue: value})
	require.NoError(t, err)
	require.Contains(t, string(encoded), `"today_consumption_revenue":{"balance_cny":"12.5","subscription_cny":"7.5","total_cny":"20","unpriced_credits":"2"}`)
	require.NoError(t, mock.ExpectationsWereMet())
}
