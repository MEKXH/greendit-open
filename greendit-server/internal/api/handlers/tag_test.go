package handlers_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"greendit-server/internal/api/handlers"
	apptag "greendit-server/internal/app/tag"
	domaintag "greendit-server/internal/domain/tag"

	"github.com/stretchr/testify/assert"
)

type tagServiceStub struct {
	apptag.Service

	getPopularTagsFn  func(ctx context.Context, limit int) ([]*domaintag.Tag, error)
	searchTagsFn      func(ctx context.Context, query string, page, limit int) ([]*domaintag.Tag, int64, error)
	getTagByIDFn      func(ctx context.Context, id uint) (*domaintag.Tag, error)
	getTagsByPostIDFn func(ctx context.Context, postID uint) ([]*domaintag.Tag, error)
	createTagFn       func(ctx context.Context, name, color, description string) (*domaintag.Tag, error)
	updateTagFn       func(ctx context.Context, id uint, updates map[string]interface{}) error
	deleteTagFn       func(ctx context.Context, id uint) error
}

func (s tagServiceStub) GetPopularTags(ctx context.Context, limit int) ([]*domaintag.Tag, error) {
	if s.getPopularTagsFn != nil {
		return s.getPopularTagsFn(ctx, limit)
	}
	return nil, nil
}

func (s tagServiceStub) SearchTags(ctx context.Context, query string, page, limit int) ([]*domaintag.Tag, int64, error) {
	if s.searchTagsFn != nil {
		return s.searchTagsFn(ctx, query, page, limit)
	}
	return nil, 0, nil
}

func (s tagServiceStub) GetTagByID(ctx context.Context, id uint) (*domaintag.Tag, error) {
	if s.getTagByIDFn != nil {
		return s.getTagByIDFn(ctx, id)
	}
	return nil, nil
}

func (s tagServiceStub) GetTagsByPostID(ctx context.Context, postID uint) ([]*domaintag.Tag, error) {
	if s.getTagsByPostIDFn != nil {
		return s.getTagsByPostIDFn(ctx, postID)
	}
	return nil, nil
}

func (s tagServiceStub) CreateTag(ctx context.Context, name, color, description string) (*domaintag.Tag, error) {
	if s.createTagFn != nil {
		return s.createTagFn(ctx, name, color, description)
	}
	return nil, nil
}

func (s tagServiceStub) UpdateTag(ctx context.Context, id uint, updates map[string]interface{}) error {
	if s.updateTagFn != nil {
		return s.updateTagFn(ctx, id, updates)
	}
	return nil
}

func (s tagServiceStub) DeleteTag(ctx context.Context, id uint) error {
	if s.deleteTagFn != nil {
		return s.deleteTagFn(ctx, id)
	}
	return nil
}

func TestTagHandler_RequireServiceUnavailable(t *testing.T) {
	handler := handlers.NewTagHandler(nil)
	router := setupTestRouter()
	router.GET("/tags/popular", handler.GetPopularTags)

	req, _ := http.NewRequest("GET", "/tags/popular", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestTagHandler_GetPopularTagsAndSearchTags(t *testing.T) {
	t.Run("popular tags clamp limit and empty dto list", func(t *testing.T) {
		handler := handlers.NewTagHandler(tagServiceStub{
			getPopularTagsFn: func(ctx context.Context, limit int) ([]*domaintag.Tag, error) {
				assert.Equal(t, 100, limit)
				return []*domaintag.Tag{}, nil
			},
		})
		router := setupTestRouter()
		router.GET("/tags/popular", handler.GetPopularTags)

		req, _ := http.NewRequest("GET", "/tags/popular?limit=999", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		body := decodeJSONMap(t, w)
		data := body["data"].(map[string]interface{})
		assert.Equal(t, float64(0), data["count"])
	})

	t.Run("search tags validation and success", func(t *testing.T) {
		called := false
		handler := handlers.NewTagHandler(tagServiceStub{
			searchTagsFn: func(ctx context.Context, query string, page, limit int) ([]*domaintag.Tag, int64, error) {
				called = true
				assert.Equal(t, "go", query)
				assert.Equal(t, 2, page)
				assert.Equal(t, 100, limit)
				return []*domaintag.Tag{{ID: 1, Name: "go", Color: "#fff", Description: "desc"}}, 1, nil
			},
		})
		router := setupTestRouter()
		router.GET("/tags/search", handler.SearchTags)

		reqInvalid, _ := http.NewRequest("GET", "/tags/search", nil)
		wInvalid := httptest.NewRecorder()
		router.ServeHTTP(wInvalid, reqInvalid)
		assert.Equal(t, http.StatusBadRequest, wInvalid.Code)
		assert.False(t, called)

		reqOK, _ := http.NewRequest("GET", "/tags/search?q=go&page=2&limit=999", nil)
		wOK := httptest.NewRecorder()
		router.ServeHTTP(wOK, reqOK)
		assert.Equal(t, http.StatusOK, wOK.Code)
		assert.True(t, called)
	})
}

func TestTagHandler_GetTagAndPostTags(t *testing.T) {
	t.Run("get tag by id success and invalid id", func(t *testing.T) {
		handler := handlers.NewTagHandler(tagServiceStub{
			getTagByIDFn: func(ctx context.Context, id uint) (*domaintag.Tag, error) {
				assert.Equal(t, uint(7), id)
				return &domaintag.Tag{ID: 7, Name: "backend", Color: "#111111", Description: "d", UsageCount: 9}, nil
			},
		})
		router := setupTestRouter()
		router.GET("/tags/:id", handler.GetTagByID)

		reqBad, _ := http.NewRequest("GET", "/tags/bad", nil)
		wBad := httptest.NewRecorder()
		router.ServeHTTP(wBad, reqBad)
		assert.Equal(t, http.StatusBadRequest, wBad.Code)

		reqOK, _ := http.NewRequest("GET", "/tags/7", nil)
		wOK := httptest.NewRecorder()
		router.ServeHTTP(wOK, reqOK)
		assert.Equal(t, http.StatusOK, wOK.Code)
	})

	t.Run("get tags by post id", func(t *testing.T) {
		handler := handlers.NewTagHandler(tagServiceStub{
			getTagsByPostIDFn: func(ctx context.Context, postID uint) ([]*domaintag.Tag, error) {
				assert.Equal(t, uint(10), postID)
				return []*domaintag.Tag{{ID: 1, Name: "go"}}, nil
			},
		})
		router := setupTestRouter()
		router.GET("/posts/:id/tags", handler.GetTagsByPostID)

		req, _ := http.NewRequest("GET", "/posts/10/tags", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	})
}

func TestTagHandler_CreateUpdateDelete(t *testing.T) {
	t.Run("create tag unauthorized and success", func(t *testing.T) {
		createCalled := false
		handler := handlers.NewTagHandler(tagServiceStub{
			createTagFn: func(ctx context.Context, name, color, description string) (*domaintag.Tag, error) {
				createCalled = true
				assert.Equal(t, "go", name)
				assert.Equal(t, "#ffffff", color)
				assert.Equal(t, "lang", description)
				return &domaintag.Tag{ID: 1, Name: name, Color: color, Description: description}, nil
			},
		})
		router := setupTestRouter()
		router.POST("/tags", handler.CreateTag)
		router.POST("/auth/tags", wrapWithAuth(1, handler.CreateTag))

		reqUnauthorized, _ := http.NewRequest("POST", "/tags", strings.NewReader(`{"name":"go"}`))
		reqUnauthorized.Header.Set("Content-Type", "application/json")
		wUnauthorized := httptest.NewRecorder()
		router.ServeHTTP(wUnauthorized, reqUnauthorized)
		assert.Equal(t, http.StatusUnauthorized, wUnauthorized.Code)
		assert.False(t, createCalled)

		reqOK, _ := http.NewRequest("POST", "/auth/tags", strings.NewReader(`{"name":"go","color":"#ffffff","description":"lang"}`))
		reqOK.Header.Set("Content-Type", "application/json")
		wOK := httptest.NewRecorder()
		router.ServeHTTP(wOK, reqOK)
		assert.Equal(t, http.StatusCreated, wOK.Code)
		assert.True(t, createCalled)
	})

	t.Run("update and delete tag", func(t *testing.T) {
		updateCalled := false
		deleteCalled := false
		handler := handlers.NewTagHandler(tagServiceStub{
			updateTagFn: func(ctx context.Context, id uint, updates map[string]interface{}) error {
				updateCalled = true
				assert.Equal(t, uint(8), id)
				assert.Equal(t, "#000000", updates["color"])
				assert.Equal(t, "updated", updates["description"])
				return nil
			},
			getTagByIDFn: func(ctx context.Context, id uint) (*domaintag.Tag, error) {
				return &domaintag.Tag{ID: id, Name: "go", Color: "#000000", Description: "updated"}, nil
			},
			deleteTagFn: func(ctx context.Context, id uint) error {
				deleteCalled = true
				assert.Equal(t, uint(8), id)
				return nil
			},
		})
		router := setupTestRouter()
		router.PUT("/tags/:id", wrapWithAuth(1, handler.UpdateTag))
		router.DELETE("/tags/:id", wrapWithAuth(1, handler.DeleteTag))

		reqUpdate, _ := http.NewRequest("PUT", "/tags/8", strings.NewReader(`{"color":"#000000","description":"updated"}`))
		reqUpdate.Header.Set("Content-Type", "application/json")
		wUpdate := httptest.NewRecorder()
		router.ServeHTTP(wUpdate, reqUpdate)
		assert.Equal(t, http.StatusOK, wUpdate.Code)
		assert.True(t, updateCalled)

		reqDelete, _ := http.NewRequest("DELETE", "/tags/8", nil)
		wDelete := httptest.NewRecorder()
		router.ServeHTTP(wDelete, reqDelete)
		assert.Equal(t, http.StatusOK, wDelete.Code)
		assert.True(t, deleteCalled)
	})
}
