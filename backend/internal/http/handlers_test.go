package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ifbest/analytics-panel/backend/internal/openapi"
	"github.com/ifbest/analytics-panel/backend/internal/service"
)

type fakeAnalyticsService struct {
	statErr error
}

func (s fakeAnalyticsService) ListVideos(_ context.Context) ([]service.Video, error) {
	return []service.Video{{ID: 1, Title: "Видео 1"}}, nil
}

func (s fakeAnalyticsService) GetVideoStatistics(_ context.Context, videoID int64) (service.VideoStatistics, error) {
	if s.statErr != nil {
		return service.VideoStatistics{}, s.statErr
	}
	return service.VideoStatistics{
		VideoID:    videoID,
		Title:      "Видео 1",
		ViewsTotal: 120,
		LikesTotal: 8,
		ViewsByDay: []int32{10, 15, 12, 18, 22, 25, 18},
	}, nil
}

type fakePinger struct {
	err error
}

func (p fakePinger) Ping(_ context.Context) error {
	return p.err
}

func TestListVideos(t *testing.T) {
	router := testRouter(fakeAnalyticsService{}, fakePinger{})

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/videos", nil)
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}

	var payload []openapi.Video
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(payload) != 1 || payload[0].ID != 1 {
		t.Fatalf("payload = %+v, want first video", payload)
	}
}

func TestGetVideoStatisticsNotFound(t *testing.T) {
	router := testRouter(fakeAnalyticsService{statErr: service.ErrVideoNotFound}, fakePinger{})

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/videos/999999/statistics", nil)
	router.ServeHTTP(response, request)

	if response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
	}

	var payload openapi.ErrorResponse
	if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Error != "Video not found" {
		t.Fatalf("error = %q, want %q", payload.Error, "Video not found")
	}
}

func TestReadyzUnavailable(t *testing.T) {
	router := testRouter(fakeAnalyticsService{}, fakePinger{err: errors.New("db down")})

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	router.ServeHTTP(response, request)

	if response.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusServiceUnavailable)
	}
}

func TestSwaggerDocs(t *testing.T) {
	router := testRouter(fakeAnalyticsService{}, fakePinger{})

	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/docs/openapi.yaml", nil)
	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if body := response.Body.String(); body != "openapi: 3.0.3\n" {
		t.Fatalf("body = %q, want openapi spec", body)
	}
}

func testRouter(analytics AnalyticsService, pinger Pinger) http.Handler {
	logger := slog.New(slog.NewTextHandler(httptest.NewRecorder(), nil))
	handler := NewHandler(analytics, pinger, logger, time.Second, []byte("openapi: 3.0.3\n"))
	router, err := NewRouter(handler)
	if err != nil {
		panic(err)
	}
	return router
}
