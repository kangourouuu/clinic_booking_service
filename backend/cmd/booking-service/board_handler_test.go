package main

import (
	dtoqueue "backend/internal/domain/dto/queue"
	"backend/internal/infrastructure/redis"
	serviceusecase "backend/internal/usecase/service_usecase"
	"backend/pkg/constants"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type boardUsecaseSpy struct {
	serviceusecase.BookingQueueUseCase
	calls int
	from  time.Time
	to    time.Time
	limit int
	rows  []*dtoqueue.BookingQueueResponse
	err   error
}

func (s *boardUsecaseSpy) GetBoardQueues(_ context.Context, from, to time.Time, limit int) ([]*dtoqueue.BookingQueueResponse, error) {
	s.calls++
	s.from, s.to, s.limit = from, to, limit
	return s.rows, s.err
}

type memoryBoardCache struct {
	entries map[string]string
	ttls    map[string]time.Duration
	sets    int
	publish []string
}

func newMemoryBoardCache() *memoryBoardCache {
	return &memoryBoardCache{entries: map[string]string{}, ttls: map[string]time.Duration{}}
}

func (m *memoryBoardCache) Get(_ context.Context, key string) (string, error) {
	value, ok := m.entries[key]
	if !ok {
		return "", errors.New("key not found")
	}
	return value, nil
}

func (m *memoryBoardCache) Set(_ context.Context, key string, value interface{}, exp time.Duration) error {
	m.sets++
	m.entries[key] = string(value.([]byte))
	m.ttls[key] = exp
	return nil
}

func (m *memoryBoardCache) Del(_ context.Context, keys ...string) error {
	for _, key := range keys {
		delete(m.entries, key)
	}
	return nil
}

func (m *memoryBoardCache) Publish(_ context.Context, channel string, _ interface{}) error {
	m.publish = append(m.publish, channel)
	return nil
}

func (m *memoryBoardCache) expireAll() { m.entries = map[string]string{} }

type brokenBoardCache struct{}

func (brokenBoardCache) Get(context.Context, string) (string, error) {
	return "", errors.New("redis down")
}

func (brokenBoardCache) Set(context.Context, string, interface{}, time.Duration) error {
	return errors.New("redis down")
}

func personRow(id int, name, status, queueNumber string) *dtoqueue.BookingQueueResponse {
	return &dtoqueue.BookingQueueResponse{
		QueueId:            id,
		PatientName:        name,
		PatientEmail:       "private@example.com",
		PatientPhoneNumber: "0901234567",
		BookingStatus:      status,
		QueueNumber:        queueNumber,
		RoomNumber:         "Room 101",
	}
}

func boardRouter(spy *boardUsecaseSpy, cache boardCache) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/board", bookingHandlers{bookingUsecase: spy, boardCache: cache}.board)
	return r
}

func getBoard(r *gin.Engine) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/board", nil))
	return rec
}

func TestBoardHitsRepositoryOncePerTTLWindow(t *testing.T) {
	spy := &boardUsecaseSpy{rows: []*dtoqueue.BookingQueueResponse{personRow(1, "Nguyen Van A", constants.BookingStatusWaiting, "A-101")}}
	cache := newMemoryBoardCache()
	r := boardRouter(spy, cache)

	first := getBoard(r)
	for i := 0; i < 49; i++ {
		assert.Equal(t, http.StatusOK, getBoard(r).Code)
	}

	assert.Equal(t, 1, spy.calls)
	assert.Equal(t, 1, cache.sets)
	assert.Equal(t, boardCacheTTL, cache.ttls[constants.QueueBoardCacheKey])
	assert.Equal(t, 5*time.Second, boardCacheTTL)
	assert.Equal(t, first.Body.String(), getBoard(r).Body.String())

	cache.expireAll()
	getBoard(r)
	assert.Equal(t, 2, spy.calls)
}

func TestBoardPublishInvalidatesCacheSoNextRequestReloads(t *testing.T) {
	spy := &boardUsecaseSpy{}
	cache := newMemoryBoardCache()
	r := boardRouter(spy, cache)

	getBoard(r)
	getBoard(r)
	require.Equal(t, 1, spy.calls)

	require.NoError(t, redis.PublishQueueUpdate(context.Background(), cache, "updated"))
	assert.Equal(t, []string{constants.CHANNEL_REDIS}, cache.publish)

	getBoard(r)
	assert.Equal(t, 2, spy.calls)
}

func TestBoardFallsBackToRepositoryWhenRedisFails(t *testing.T) {
	spy := &boardUsecaseSpy{rows: []*dtoqueue.BookingQueueResponse{personRow(1, "Tran B", constants.BookingStatusInProgress, "A-102")}}
	r := boardRouter(spy, brokenBoardCache{})

	for i := 0; i < 3; i++ {
		rec := getBoard(r)
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Contains(t, rec.Body.String(), `"queue_number":"A-102"`)
	}

	assert.Equal(t, 3, spy.calls)
}

func TestBoardWorksWithoutRedisConfigured(t *testing.T) {
	spy := &boardUsecaseSpy{}
	r := boardRouter(spy, nil)

	assert.Equal(t, http.StatusOK, getBoard(r).Code)
	assert.Equal(t, http.StatusOK, getBoard(r).Code)
	assert.Equal(t, 2, spy.calls)
}

func TestBoardRequestsOnlyTodayInClinicTimeWithRowLimit(t *testing.T) {
	spy := &boardUsecaseSpy{}
	r := boardRouter(spy, newMemoryBoardCache())

	before := time.Now()
	getBoard(r)
	after := time.Now()

	assert.False(t, spy.from.After(before))
	assert.True(t, spy.to.After(after))
	assert.Equal(t, 24*time.Hour, spy.to.Sub(spy.from))
	assert.Equal(t, 0, spy.from.In(clinicLocation).Hour())
	assert.Equal(t, boardRowLimit, spy.limit)
}

func TestClinicDayBoundsFollowClinicMidnightNotUTC(t *testing.T) {
	cases := map[string]struct {
		now  time.Time
		from time.Time
		to   time.Time
	}{
		"23:59:59 clinic time is still the same day": {
			now:  time.Date(2026, 12, 9, 16, 59, 59, 0, time.UTC),
			from: time.Date(2026, 12, 8, 17, 0, 0, 0, time.UTC),
			to:   time.Date(2026, 12, 9, 17, 0, 0, 0, time.UTC),
		},
		"clinic midnight starts the next day": {
			now:  time.Date(2026, 12, 9, 17, 0, 0, 0, time.UTC),
			from: time.Date(2026, 12, 9, 17, 0, 0, 0, time.UTC),
			to:   time.Date(2026, 12, 10, 17, 0, 0, 0, time.UTC),
		},
		"UTC afternoon belongs to the following clinic day": {
			now:  time.Date(2026, 12, 9, 20, 30, 0, 0, time.UTC),
			from: time.Date(2026, 12, 9, 17, 0, 0, 0, time.UTC),
			to:   time.Date(2026, 12, 10, 17, 0, 0, 0, time.UTC),
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			from, to := clinicDayBounds(tc.now)
			assert.True(t, tc.from.Equal(from), "from %s", from)
			assert.True(t, tc.to.Equal(to), "to %s", to)
		})
	}
}

func TestBoardExposesNoPersonalFieldsAndKeepsShape(t *testing.T) {
	spy := &boardUsecaseSpy{rows: []*dtoqueue.BookingQueueResponse{
		personRow(1, "Nguyen Van An", constants.BookingStatusInProgress, "A-101"),
		personRow(2, "Le Thi Binh", constants.BookingStatusWaiting, "A-102"),
		personRow(3, "Pham Cuong", constants.BookingStatusCompleted, "A-103"),
	}}
	body := getBoard(boardRouter(spy, newMemoryBoardCache())).Body.Bytes()

	var decoded map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(body, &decoded))
	assert.ElementsMatch(t, []string{"now_serving", "up_next", "completed", "total_in_queue", "timestamp"}, keysOf(decoded))

	var nowServing map[string]any
	require.NoError(t, json.Unmarshal(decoded["now_serving"], &nowServing))
	assert.ElementsMatch(t, []string{"queue_number", "patient_name", "booking_status", "room_number"}, keysOf(nowServing))
	assert.Equal(t, "N***** V** A*", nowServing["patient_name"])

	for _, secret := range []string{"Nguyen", "Le Thi", "Pham", "private@example.com", "0901234567", "patient_id", "patient_email"} {
		assert.NotContains(t, string(body), secret)
	}
	assert.JSONEq(t, "3", string(decoded["total_in_queue"]))
}

func TestBoardRepositoryFailureReturnsGenericErrorAndCachesNothing(t *testing.T) {
	spy := &boardUsecaseSpy{err: errors.New(`pq: relation "booking_queue" password=hunter2`)}
	cache := newMemoryBoardCache()

	rec := getBoard(boardRouter(spy, cache))

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.NotContains(t, rec.Body.String(), "hunter2")
	assert.NotContains(t, rec.Body.String(), "booking_queue")
	assert.Zero(t, cache.sets)
}

func keysOf[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	return keys
}
