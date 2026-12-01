package admin

import (
	"context"
	"net/http"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

var dashboardConsumptionRevenueCache = newSnapshotCache(30 * time.Second)

func (h *DashboardHandler) GetTodayConsumptionRevenue(c *gin.Context) {
	result := h.loadTodayConsumptionRevenue(c.Request.Context(), 15*time.Second)
	if result == nil {
		response.Error(c, http.StatusServiceUnavailable, "消费折合暂时无法加载")
		return
	}
	response.Success(c, result)
}

func (h *DashboardHandler) todayConsumptionRevenue(ctx context.Context) *service.DashboardConsumptionRevenue {
	return h.loadTodayConsumptionRevenue(ctx, 5*time.Second)
}

func (h *DashboardHandler) loadTodayConsumptionRevenue(ctx context.Context, timeout time.Duration) *service.DashboardConsumptionRevenue {
	if h.businessService == nil {
		return nil
	}
	start := timezone.Today()
	value, _, err := dashboardConsumptionRevenueCache.GetOrLoad(start.Format(time.RFC3339), func() (any, error) {
		queryCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
		defer cancel()
		result, err := h.businessService.DashboardConsumptionRevenue(queryCtx, start, start.AddDate(0, 0, 1))
		if err != nil {
			logger.L().Warn("dashboard.consumption_revenue.load_failed", zap.Error(err))
		}
		return result, err
	})
	if err != nil {
		return nil
	}
	result, _ := value.Payload.(*service.DashboardConsumptionRevenue)
	return result
}
