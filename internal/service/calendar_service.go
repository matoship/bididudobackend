package service

import (
	"context"

	"github.com/bididudobackend/server/internal/logging"
	"github.com/bididudobackend/server/internal/metrics"
	"github.com/bididudobackend/server/internal/models"
	"github.com/bididudobackend/server/internal/repository"
)

type CalendarService struct {
	repo    *repository.CalendarRepository
	metrics *metrics.Recorder
	logger  logging.Logger
}

func NewCalendarService(repo *repository.CalendarRepository, metrics *metrics.Recorder, logger logging.Logger) *CalendarService {
	return &CalendarService{
		repo:    repo,
		metrics: metrics,
		logger:  logger,
	}
}

func (s *CalendarService) UpsertCalendar(ctx context.Context, uid, calendarID string, content map[string]any) (*models.CalendarHead, error) {
	head, err := s.repo.UpsertCalendar(ctx, uid, calendarID, content)
	if err != nil {
		return nil, err
	}
	s.metrics.CalendarVersionChurn.WithLabelValues(calendarID).Inc()
	s.logger.WithFields(map[string]any{"user_hash": logging.UserHash(uid), "calendar_id": calendarID, "version": head.Version}).Info("calendar upserted")
	return head, nil
}

func (s *CalendarService) GetCalendar(ctx context.Context, uid, calendarID string) (*models.CalendarHead, error) {
	return s.repo.GetCalendar(ctx, uid, calendarID)
}

func (s *CalendarService) ListVersions(ctx context.Context, uid, calendarID string, limit int) ([]*models.CalendarVersion, error) {
	return s.repo.ListVersions(ctx, uid, calendarID, limit)
}

func (s *CalendarService) GetVersion(ctx context.Context, uid, versionID string) (*models.CalendarVersion, error) {
	return s.repo.GetVersion(ctx, uid, versionID)
}
