package service

import (
	"context"
	"errors"
	"testing"
)

type fakeAnalyticsRepository struct {
	listAuthorID int64
	statVideoID  int64
	statAuthorID int64
	statErr      error
}

func (r *fakeAnalyticsRepository) ListVideos(_ context.Context, authorID int64) ([]Video, error) {
	r.listAuthorID = authorID
	return []Video{{ID: 1, Title: "Видео 1"}}, nil
}

func (r *fakeAnalyticsRepository) GetVideoStatistics(_ context.Context, videoID int64, authorID int64) (VideoStatistics, error) {
	r.statVideoID = videoID
	r.statAuthorID = authorID
	if r.statErr != nil {
		return VideoStatistics{}, r.statErr
	}
	return VideoStatistics{VideoID: videoID, Title: "Видео 1", ViewsTotal: 10, LikesTotal: 2, ViewsByDay: []int32{1, 1, 1, 1, 2, 2, 2}}, nil
}

func TestAnalyticsServiceUsesDefaultAuthor(t *testing.T) {
	repository := &fakeAnalyticsRepository{}
	service := NewAnalyticsService(repository)

	_, err := service.ListVideos(context.Background())
	if err != nil {
		t.Fatalf("ListVideos returned error: %v", err)
	}

	if repository.listAuthorID != DefaultAuthorID {
		t.Fatalf("author id = %d, want %d", repository.listAuthorID, DefaultAuthorID)
	}

	_, err = service.GetVideoStatistics(context.Background(), 3)
	if err != nil {
		t.Fatalf("GetVideoStatistics returned error: %v", err)
	}

	if repository.statVideoID != 3 {
		t.Fatalf("video id = %d, want 3", repository.statVideoID)
	}
	if repository.statAuthorID != DefaultAuthorID {
		t.Fatalf("author id = %d, want %d", repository.statAuthorID, DefaultAuthorID)
	}
}

func TestAnalyticsServiceRejectsInvalidVideoID(t *testing.T) {
	service := NewAnalyticsService(&fakeAnalyticsRepository{})

	_, err := service.GetVideoStatistics(context.Background(), 0)
	if !errors.Is(err, ErrVideoNotFound) {
		t.Fatalf("error = %v, want ErrVideoNotFound", err)
	}
}
