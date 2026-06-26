package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/ifbest/analytics-panel/backend/internal/repository/postgres/sqlc"
	"github.com/ifbest/analytics-panel/backend/internal/service"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AnalyticsRepository struct {
	queries *sqlc.Queries
}

func NewAnalyticsRepository(pool *pgxpool.Pool) *AnalyticsRepository {
	return &AnalyticsRepository{queries: sqlc.New(pool)}
}

func (r *AnalyticsRepository) ListVideos(ctx context.Context, authorID int64) ([]service.Video, error) {
	rows, err := r.queries.ListVideos(ctx, authorID)
	if err != nil {
		return nil, fmt.Errorf("list videos: %w", err)
	}

	videos := make([]service.Video, 0, len(rows))
	for _, row := range rows {
		videos = append(videos, service.Video{
			ID:    row.ID,
			Title: row.Title,
		})
	}

	return videos, nil
}

func (r *AnalyticsRepository) GetVideoStatistics(ctx context.Context, videoID int64, authorID int64) (service.VideoStatistics, error) {
	row, err := r.queries.GetVideoStatistics(ctx, sqlc.GetVideoStatisticsParams{
		VideoID:  videoID,
		AuthorID: authorID,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return service.VideoStatistics{}, service.ErrVideoNotFound
	}
	if err != nil {
		return service.VideoStatistics{}, fmt.Errorf("get video statistics: %w", err)
	}

	return service.VideoStatistics{
		VideoID:    row.VideoID,
		Title:      row.Title,
		ViewsTotal: row.ViewsTotal,
		LikesTotal: row.LikesTotal,
		ViewsByDay: row.ViewsByDay,
	}, nil
}
