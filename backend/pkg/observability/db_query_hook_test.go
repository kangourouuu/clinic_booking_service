package observability

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"io"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
)

func TestSlowQueryThresholdBoundary(t *testing.T) {
	cases := map[string]struct {
		elapsed time.Duration
		slow    bool
	}{
		"199ms is fast":                      {199 * time.Millisecond, false},
		"200ms is not slower than threshold": {200 * time.Millisecond, false},
		"201ms is slow":                      {201 * time.Millisecond, true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.slow, isSlowQuery(tc.elapsed, SlowQueryThreshold))
		})
	}
}

func TestNormalizeOperationBoundsLabelCardinality(t *testing.T) {
	assert.Equal(t, "SELECT", normalizeOperation("SELECT"))
	assert.Equal(t, "INSERT", normalizeOperation("INSERT"))
	assert.Equal(t, "UPDATE", normalizeOperation("UPDATE"))
	assert.Equal(t, "DELETE", normalizeOperation("DELETE"))
	assert.Equal(t, "OTHER", normalizeOperation("ALTER"))
	assert.Equal(t, "OTHER", normalizeOperation(""))
}

type sleepingDriver struct{ delay time.Duration }

func (d sleepingDriver) Open(string) (driver.Conn, error) { return sleepingConn(d), nil }

type sleepingConn struct{ delay time.Duration }

func (c sleepingConn) Prepare(string) (driver.Stmt, error) { return nil, driver.ErrSkip }
func (c sleepingConn) Close() error                        { return nil }
func (c sleepingConn) Begin() (driver.Tx, error)           { return nil, driver.ErrSkip }
func (c sleepingConn) ExecContext(context.Context, string, []driver.NamedValue) (driver.Result, error) {
	time.Sleep(c.delay)
	return driver.RowsAffected(1), nil
}
func (c sleepingConn) QueryContext(context.Context, string, []driver.NamedValue) (driver.Rows, error) {
	time.Sleep(c.delay)
	return emptyRows{}, nil
}

type emptyRows struct{}

func (emptyRows) Columns() []string         { return []string{"queue_id"} }
func (emptyRows) Close() error              { return nil }
func (emptyRows) Next([]driver.Value) error { return io.EOF }

type secretRow struct {
	bun.BaseModel `bun:"table:booking_queue"`
	QueueID       int    `bun:"queue_id,pk"`
	PatientName   string `bun:"patient_name"`
}

func newHookedDB(t *testing.T, delay time.Duration, logs *bytes.Buffer, threshold time.Duration) *bun.DB {
	t.Helper()
	logger := logrus.New()
	logger.SetOutput(logs)
	logger.SetFormatter(&logrus.JSONFormatter{})

	db := bun.NewDB(sql.OpenDB(connectorFor(sleepingDriver{delay})), pgdialect.New())
	db.AddQueryHook(&QueryHook{log: logger, slowThreshold: threshold})
	t.Cleanup(func() { _ = db.Close() })
	return db
}

type connectorFor sleepingDriver

func (c connectorFor) Connect(context.Context) (driver.Conn, error) { return sleepingConn(c), nil }
func (c connectorFor) Driver() driver.Driver                        { return sleepingDriver(c) }

func TestSlowQueryLogsOperationAndTableButNeverArguments(t *testing.T) {
	var logs bytes.Buffer
	db := newHookedDB(t, 20*time.Millisecond, &logs, 5*time.Millisecond)

	var rows []secretRow
	err := db.NewSelect().Model(&rows).Where("patient_name = ?", "Nguyen Van Secret").Where("queue_id = ?", 424242).Scan(context.Background())
	require.NoError(t, err)

	out := logs.String()
	assert.Contains(t, out, `"operation":"SELECT"`)
	assert.Contains(t, out, `"table":"booking_queue"`)
	assert.Contains(t, out, "slow database query")
	assert.NotContains(t, out, "Nguyen Van Secret")
	assert.NotContains(t, out, "424242")
	assert.NotContains(t, out, "patient_name")
}

func TestFastQueryIsNotLogged(t *testing.T) {
	var logs bytes.Buffer
	db := newHookedDB(t, 0, &logs, time.Minute)

	var rows []secretRow
	require.NoError(t, db.NewSelect().Model(&rows).Scan(context.Background()))

	assert.Empty(t, logs.String())
}

func sampleCount(t *testing.T, operation string) uint64 {
	t.Helper()
	metric := &dto.Metric{}
	require.NoError(t, dbQueryDuration.WithLabelValues(operation).(prometheus.Metric).Write(metric))
	return metric.GetHistogram().GetSampleCount()
}

func TestQueryDurationRecordedByOperation(t *testing.T) {
	var logs bytes.Buffer
	db := newHookedDB(t, 0, &logs, time.Minute)
	updatesBefore, deletesBefore, selectsBefore := sampleCount(t, "UPDATE"), sampleCount(t, "DELETE"), sampleCount(t, "SELECT")

	row := &secretRow{QueueID: 1, PatientName: "x"}
	_, err := db.NewUpdate().Model(row).WherePK().Exec(context.Background())
	require.NoError(t, err)
	_, err = db.NewDelete().Model(row).WherePK().Exec(context.Background())
	require.NoError(t, err)

	assert.Equal(t, updatesBefore+1, sampleCount(t, "UPDATE"))
	assert.Equal(t, deletesBefore+1, sampleCount(t, "DELETE"))
	assert.Equal(t, selectsBefore, sampleCount(t, "SELECT"))
}
