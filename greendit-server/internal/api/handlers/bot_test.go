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
	appbot "greendit-server/internal/app/bot"
	"greendit-server/internal/models"

	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type botServiceStub struct {
	appbot.Service
	getBotUserFn func(ctx context.Context) (*models.User, error)
}

func (s botServiceStub) GetBotUser(ctx context.Context) (*models.User, error) {
	if s.getBotUserFn != nil {
		return s.getBotUserFn(ctx)
	}
	return nil, nil
}

type botRows struct {
	columns []string
	rows    [][]driver.Value
	index   int
}

func (r *botRows) Columns() []string {
	return r.columns
}

func (r *botRows) Close() error {
	return nil
}

func (r *botRows) Next(dest []driver.Value) error {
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

type botDBDriver struct {
	queryFn func(query string) (driver.Rows, error)
}

type botDBConn struct {
	queryFn func(query string) (driver.Rows, error)
}

func (d *botDBDriver) Open(name string) (driver.Conn, error) {
	return &botDBConn{queryFn: d.queryFn}, nil
}

func (c *botDBConn) Prepare(query string) (driver.Stmt, error) {
	return nil, errors.New("not implemented")
}

func (c *botDBConn) Close() error {
	return nil
}

func (c *botDBConn) Begin() (driver.Tx, error) {
	return nil, errors.New("not implemented")
}

func (c *botDBConn) Ping(ctx context.Context) error {
	return nil
}

func (c *botDBConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	return driver.RowsAffected(0), nil
}

func (c *botDBConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if c.queryFn != nil {
		return c.queryFn(query)
	}
	return &botRows{columns: []string{"value"}, rows: [][]driver.Value{}}, nil
}

var botDriverCounter uint64

func newBotTestDB(t *testing.T, failUsersQuery bool) *gorm.DB {
	t.Helper()

	driverName := fmt.Sprintf("bot_db_driver_%d", atomic.AddUint64(&botDriverCounter, 1))
	sql.Register(driverName, &botDBDriver{
		queryFn: func(query string) (driver.Rows, error) {
			lower := strings.ToLower(query)

			if strings.Contains(lower, "version") {
				return &botRows{
					columns: []string{"version"},
					rows:    [][]driver.Value{{"PostgreSQL 15.0"}},
				}, nil
			}

			if strings.Contains(lower, `from "users"`) || strings.Contains(lower, "from users") {
				if failUsersQuery {
					return nil, errors.New("users query failed")
				}
				return &botRows{
					columns: []string{"id", "username", "avatar", "bio", "bot_provider"},
					rows: [][]driver.Value{
						{int64(1), "bot_alpha", "alpha.png", "assistant bot", "openai"},
						{int64(2), "bot_beta", "beta.png", "helper bot", "claude"},
					},
				}, nil
			}

			if strings.Contains(lower, "from bot_interactions") {
				return &botRows{
					columns: []string{"total", "success", "failed", "avg_time_ms", "total_token"},
					rows: [][]driver.Value{
						{int64(10), int64(8), int64(2), float64(120.5), int64(3000)},
					},
				}, nil
			}

			return &botRows{
				columns: []string{"value"},
				rows:    [][]driver.Value{},
			}, nil
		},
	})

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

func TestBotHandler_ListBots(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		handler := handlers.NewBotHandler(botServiceStub{}, newBotTestDB(t, false))
		router := setupTestRouter()
		router.GET("/bots", handler.ListBots)

		req, _ := http.NewRequest("GET", "/bots", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		body := decodeJSONMap(t, w)
		data := body["data"].([]interface{})
		assert.Len(t, data, 2)
		first := data[0].(map[string]interface{})
		assert.Equal(t, "bot_alpha", first["username"])
		assert.Equal(t, "openai", first["provider"])
	})

	t.Run("database error", func(t *testing.T) {
		handler := handlers.NewBotHandler(botServiceStub{}, newBotTestDB(t, true))
		router := setupTestRouter()
		router.GET("/bots", handler.ListBots)

		req, _ := http.NewRequest("GET", "/bots", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})
}

func TestBotHandler_GetBotStats(t *testing.T) {
	t.Run("service unavailable", func(t *testing.T) {
		handler := handlers.NewBotHandler(nil, newBotTestDB(t, false))
		router := setupTestRouter()
		router.GET("/bots/stats", handler.GetBotStats)

		req, _ := http.NewRequest("GET", "/bots/stats", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

	t.Run("get bot user error", func(t *testing.T) {
		handler := handlers.NewBotHandler(botServiceStub{
			getBotUserFn: func(ctx context.Context) (*models.User, error) {
				return nil, errors.New("bot user missing")
			},
		}, newBotTestDB(t, false))
		router := setupTestRouter()
		router.GET("/bots/stats", handler.GetBotStats)

		req, _ := http.NewRequest("GET", "/bots/stats", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

	t.Run("success", func(t *testing.T) {
		handler := handlers.NewBotHandler(botServiceStub{
			getBotUserFn: func(ctx context.Context) (*models.User, error) {
				return &models.User{ID: 42, Username: "bot_alpha"}, nil
			},
		}, newBotTestDB(t, false))
		router := setupTestRouter()
		router.GET("/bots/stats", handler.GetBotStats)

		req, _ := http.NewRequest("GET", "/bots/stats", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		body := decodeJSONMap(t, w)
		data := body["data"].(map[string]interface{})
		assert.Equal(t, float64(10), data["total_interactions"])
		assert.Equal(t, float64(8), data["success_count"])
		assert.Equal(t, float64(2), data["failed_count"])
		assert.Equal(t, float64(80), data["success_rate"])
		assert.Equal(t, float64(120), data["avg_response_time_ms"])
		assert.Equal(t, float64(3000), data["total_tokens_used"])
	})
}
