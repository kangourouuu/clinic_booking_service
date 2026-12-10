package observability

import (
	"context"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/sirupsen/logrus"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/schema"
)

const (
	SlowQueryThreshold = 200 * time.Millisecond
	otherOperation     = "OTHER"
	unknownTable       = "unknown"
)

var dbQueryDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
	Name:    "db_query_duration_seconds",
	Help:    "Database query duration in seconds, by SQL operation.",
	Buckets: prometheus.DefBuckets,
}, []string{"operation"})

func isSlowQuery(elapsed, threshold time.Duration) bool {
	return elapsed > threshold
}

func normalizeOperation(operation string) string {
	switch operation {
	case "SELECT", "INSERT", "UPDATE", "DELETE":
		return operation
	}
	return otherOperation
}

func tableName(model bun.Model) string {
	if tableModel, ok := model.(interface{ Table() *schema.Table }); ok && tableModel.Table() != nil {
		return tableModel.Table().Name
	}
	return unknownTable
}

type QueryHook struct {
	log           logrus.FieldLogger
	slowThreshold time.Duration
}

func NewQueryHook() *QueryHook {
	return &QueryHook{log: logrus.StandardLogger(), slowThreshold: SlowQueryThreshold}
}

func (h *QueryHook) BeforeQuery(ctx context.Context, _ *bun.QueryEvent) context.Context {
	return ctx
}

func (h *QueryHook) AfterQuery(_ context.Context, event *bun.QueryEvent) {
	elapsed := time.Since(event.StartTime)
	operation := normalizeOperation(event.Operation())
	dbQueryDuration.WithLabelValues(operation).Observe(elapsed.Seconds())

	if isSlowQuery(elapsed, h.slowThreshold) {
		h.log.WithFields(logrus.Fields{
			"operation":   operation,
			"table":       tableName(event.Model),
			"duration_ms": elapsed.Milliseconds(),
		}).Warn("slow database query")
	}
}
