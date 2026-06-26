package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/ifbest/analytics-panel/backend/internal/openapi"
	"github.com/ifbest/analytics-panel/backend/internal/service"
)

type AnalyticsService interface {
	ListVideos(ctx context.Context) ([]service.Video, error)
	GetVideoStatistics(ctx context.Context, videoID int64) (service.VideoStatistics, error)
}

type Pinger interface {
	Ping(ctx context.Context) error
}

type Handler struct {
	analytics        AnalyticsService
	pinger           Pinger
	logger           *slog.Logger
	readinessTimeout time.Duration
	openAPISpec      []byte
}

func NewHandler(analytics AnalyticsService, pinger Pinger, logger *slog.Logger, readinessTimeout time.Duration, openAPISpec []byte) *Handler {
	return &Handler{
		analytics:        analytics,
		pinger:           pinger,
		logger:           logger,
		readinessTimeout: readinessTimeout,
		openAPISpec:      openAPISpec,
	}
}

func (h *Handler) GetHealthz(_ context.Context) (*openapi.StatusResponse, error) {
	return &openapi.StatusResponse{Status: "ok"}, nil
}

func (h *Handler) GetReadyz(ctx context.Context) (openapi.GetReadyzRes, error) {
	ctx, cancel := context.WithTimeout(ctx, h.readinessTimeout)
	defer cancel()

	if err := h.pinger.Ping(ctx); err != nil {
		return &openapi.ErrorResponse{Error: "PostgreSQL is not ready"}, nil
	}

	return &openapi.StatusResponse{Status: "ready"}, nil
}

func (h *Handler) ListVideos(ctx context.Context) (openapi.ListVideosRes, error) {
	videos, err := h.analytics.ListVideos(ctx)
	if err != nil {
		h.logger.Error("list videos failed", "error", err)
		return &openapi.ErrorResponse{Error: "Internal server error"}, nil
	}

	response := make(openapi.ListVideosOKApplicationJSON, 0, len(videos))
	for _, video := range videos {
		response = append(response, openapi.Video{
			ID:    video.ID,
			Title: video.Title,
		})
	}

	return &response, nil
}

func (h *Handler) GetVideoStatistics(ctx context.Context, params openapi.GetVideoStatisticsParams) (openapi.GetVideoStatisticsRes, error) {
	statistics, err := h.analytics.GetVideoStatistics(ctx, params.ID)
	if errors.Is(err, service.ErrVideoNotFound) {
		return &openapi.GetVideoStatisticsNotFound{Error: "Video not found"}, nil
	}
	if err != nil {
		h.logger.Error("get video statistics failed", "error", err, "video_id", params.ID)
		return &openapi.GetVideoStatisticsInternalServerError{Error: "Internal server error"}, nil
	}

	return &openapi.VideoStatistics{
		VideoID:    statistics.VideoID,
		Title:      statistics.Title,
		ViewsTotal: statistics.ViewsTotal,
		LikesTotal: statistics.LikesTotal,
		ViewsByDay: statistics.ViewsByDay,
	}, nil
}
