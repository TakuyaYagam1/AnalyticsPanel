package service

import (
	"context"
	"errors"
)

const DefaultAuthorID int64 = 1

var ErrVideoNotFound = errors.New("video not found")

type Video struct {
	ID    int64
	Title string
}

type VideoStatistics struct {
	VideoID    int64
	Title      string
	ViewsTotal int32
	LikesTotal int32
	ViewsByDay []int32
}

type AnalyticsRepository interface {
	ListVideos(ctx context.Context, authorID int64) ([]Video, error)
	GetVideoStatistics(ctx context.Context, videoID int64, authorID int64) (VideoStatistics, error)
}

type AnalyticsService struct {
	repository AnalyticsRepository
	authorID   int64
}

func NewAnalyticsService(repository AnalyticsRepository) *AnalyticsService {
	return &AnalyticsService{
		repository: repository,
		authorID:   DefaultAuthorID,
	}
}

func (s *AnalyticsService) ListVideos(ctx context.Context) ([]Video, error) {
	return s.repository.ListVideos(ctx, s.authorID)
}

func (s *AnalyticsService) GetVideoStatistics(ctx context.Context, videoID int64) (VideoStatistics, error) {
	if videoID <= 0 {
		return VideoStatistics{}, ErrVideoNotFound
	}

	return s.repository.GetVideoStatistics(ctx, videoID, s.authorID)
}
