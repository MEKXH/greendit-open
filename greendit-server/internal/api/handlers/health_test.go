package handlers_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"greendit-server/internal/api/handlers"
	"greendit-server/internal/infra/cache"
	"greendit-server/internal/infra/queue"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type healthCacheStub struct {
	cache.CacheService
	pingErr error
}

func (s healthCacheStub) Ping(ctx context.Context) error {
	return s.pingErr
}

type healthQueueStub struct {
	queue.QueueService
	connected bool
}

func (s healthQueueStub) IsConnected() bool {
	return s.connected
}

type pingDriver struct {
	pingErr error
}

type pingConn struct {
	pingErr error
}

type staticRows struct {
	columns []string
	rows    [][]driver.Value
	index   int
}

func (d *pingDriver) Open(name string) (driver.Conn, error) {
	return &pingConn{pingErr: d.pingErr}, nil
}

func (c *pingConn) Prepare(query string) (driver.Stmt, error) {
	return nil, errors.New("not implemented")
}

func (c *pingConn) Close() error {
	return nil
}

func (c *pingConn) Begin() (driver.Tx, error) {
	return nil, errors.New("not implemented")
}

func (c *pingConn) Ping(ctx context.Context) error {
	return c.pingErr
}

func (c *pingConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	return driver.RowsAffected(0), nil
}

func (c *pingConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	lower := strings.ToLower(query)
	if strings.Contains(lower, "version") {
		return &staticRows{
			columns: []string{"version"},
			rows:    [][]driver.Value{{"PostgreSQL 15.0"}},
		}, nil
	}

	return &staticRows{
		columns: []string{"value"},
		rows:    [][]driver.Value{},
	}, nil
}

func (r *staticRows) Columns() []string {
	return r.columns
}

func (r *staticRows) Close() error {
	return nil
}

func (r *staticRows) Next(dest []driver.Value) error {
	if r.index >= len(r.rows) {
		return io.EOF
	}
	row := r.rows[r.index]
	for i := range dest {
		if i < len(row) {
			dest[i] = row[i]
		} else {
			dest[i] = nil
		}
	}
	r.index++
	return nil
}

var pingDriverCounter uint64

func newHealthTestDB(t *testing.T, pingErr error) *gorm.DB {
	t.Helper()

	driverName := fmt.Sprintf("health_ping_driver_%d", atomic.AddUint64(&pingDriverCounter, 1))
	sql.Register(driverName, &pingDriver{pingErr: pingErr})

	sqlDB, err := sql.Open(driverName, "")
	if err != nil {
		t.Fatalf("open sql db failed: %v", err)
	}

	db, err := gorm.Open(postgres.New(postgres.Config{
		Conn:                 sqlDB,
		PreferSimpleProtocol: true,
	}), &gorm.Config{
		DisableAutomaticPing: true,
	})
	if err != nil {
		_ = sqlDB.Close()
		t.Fatalf("open gorm db failed: %v", err)
	}

	t.Cleanup(func() {
		_ = sqlDB.Close()
	})

	return db
}

func TestHealthHandler_HealthCheck(t *testing.T) {
	t.Run("healthy with default version and disabled optional services", func(t *testing.T) {
		db := newHealthTestDB(t, nil)
		handler := handlers.NewHealthHandler(db, nil, nil, "")

		router := setupTestRouter()
		router.GET("/health", handler.HealthCheck)

		req, _ := http.NewRequest("GET", "/health", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		body := decodeJSONMap(t, w)
		assert.Equal(t, "healthy", body["status"])
		assert.Equal(t, "dev", body["version"])

		services := body["services"].(map[string]interface{})
		postgres := services["postgresql"].(map[string]interface{})
		redis := services["redis"].(map[string]interface{})
		rabbit := services["rabbitmq"].(map[string]interface{})
		assert.Equal(t, "healthy", postgres["status"])
		assert.Equal(t, "disabled", redis["status"])
		assert.Equal(t, "disabled", rabbit["status"])
	})

	t.Run("unhealthy when database ping fails", func(t *testing.T) {
		db := newHealthTestDB(t, errors.New("ping failed"))
		handler := handlers.NewHealthHandler(db, nil, nil, "v1.0.0")

		router := setupTestRouter()
		router.GET("/health", handler.HealthCheck)

		req, _ := http.NewRequest("GET", "/health", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusServiceUnavailable, w.Code)
		body := decodeJSONMap(t, w)
		assert.Equal(t, "unhealthy", body["status"])

		services := body["services"].(map[string]interface{})
		postgres := services["postgresql"].(map[string]interface{})
		assert.Equal(t, "unhealthy", postgres["status"])
	})

	t.Run("degraded when redis or rabbitmq unhealthy", func(t *testing.T) {
		db := newHealthTestDB(t, nil)
		handler := handlers.NewHealthHandler(
			db,
			healthCacheStub{pingErr: errors.New("redis down")},
			healthQueueStub{connected: false},
			"v2.0.0",
		)

		router := setupTestRouter()
		router.GET("/health", handler.HealthCheck)

		req, _ := http.NewRequest("GET", "/health", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		body := decodeJSONMap(t, w)
		assert.Equal(t, "degraded", body["status"])

		services := body["services"].(map[string]interface{})
		redis := services["redis"].(map[string]interface{})
		rabbit := services["rabbitmq"].(map[string]interface{})
		assert.Equal(t, "unhealthy", redis["status"])
		assert.Equal(t, "unhealthy", rabbit["status"])
	})
}

func TestHealthHandler_LivenessAndReadiness(t *testing.T) {
	t.Run("liveness always alive", func(t *testing.T) {
		db := newHealthTestDB(t, nil)
		handler := handlers.NewHealthHandler(db, nil, nil, "v")

		router := setupTestRouter()
		router.GET("/livez", handler.SimpleLivenessCheck)

		req, _ := http.NewRequest("GET", "/livez", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		body := decodeJSONMap(t, w)
		assert.Equal(t, "alive", body["status"])
	})

	t.Run("readiness ready when db healthy", func(t *testing.T) {
		db := newHealthTestDB(t, nil)
		handler := handlers.NewHealthHandler(db, nil, nil, "v")

		router := setupTestRouter()
		router.GET("/readyz", handler.SimpleReadinessCheck)

		req, _ := http.NewRequest("GET", "/readyz", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		body := decodeJSONMap(t, w)
		assert.Equal(t, "ready", body["status"])
	})

	t.Run("readiness not ready when db unhealthy", func(t *testing.T) {
		db := newHealthTestDB(t, errors.New("db down"))
		handler := handlers.NewHealthHandler(db, nil, nil, "v")

		router := setupTestRouter()
		router.GET("/readyz", handler.SimpleReadinessCheck)

		req, _ := http.NewRequest("GET", "/readyz", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusServiceUnavailable, w.Code)
		body := decodeJSONMap(t, w)
		assert.Equal(t, "not ready", body["status"])
	})
}
