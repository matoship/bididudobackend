package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/bididudobackend/server/internal/logging"
	"github.com/bididudobackend/server/internal/metrics"
	"github.com/bididudobackend/server/internal/models"
	"github.com/bididudobackend/server/internal/repository"
	"github.com/bididudobackend/server/internal/utils"
)

type PresenceService struct {
	repo         *repository.PresenceRepository
	calendarRepo *repository.CalendarRepository
	metrics      *metrics.Recorder
	logger       logging.Logger
}

func NewPresenceService(repo *repository.PresenceRepository, calendarRepo *repository.CalendarRepository, metrics *metrics.Recorder, logger logging.Logger) *PresenceService {
	return &PresenceService{
		repo:         repo,
		calendarRepo: calendarRepo,
		metrics:      metrics,
		logger:       logger,
	}
}

func (s *PresenceService) UpsertPresence(ctx context.Context, uid string, req *models.PresenceUpsertRequest) (*models.PresenceSnapshot, error) {
	when, err := utils.ParseISOTime(req.WhenTS)
	if err != nil {
		return nil, fmt.Errorf("invalid when_ts: %w", err)
	}
	dedupeKey := fmt.Sprintf("%s-%s", uid, utils.TruncateToMinute(when).Format("200601021504"))

	snapshot := &models.PresenceSnapshot{
		UserID:         uid,
		CalendarID:     req.CalendarID,
		EventID:        req.EventID,
		WhenTS:         when.UTC(),
		LocalTZ:        req.LocalTZ,
		LocalTimeRange: req.LocalTimeRange,
		Location:       req.Location,
		ActivityTag:    req.ActivityTag,
		Source:         req.Source,
		UpdatedAt:      time.Now().UTC(),
	}
	if req.Confidence != nil {
		snapshot.Confidence = *req.Confidence
	} else {
		snapshot.Confidence = 1
	}

	if snapshot.EventID == "" {
		if err := s.mapEventID(ctx, uid, snapshot); err != nil {
			s.logger.WithFields(map[string]any{"user_hash": logging.UserHash(uid)}).Error("failed to map event id", err)
		}
	}

	entry, err := s.repo.UpsertPresence(ctx, snapshot, dedupeKey)
	if err != nil {
		return nil, err
	}
	s.metrics.PresenceWrites.Inc()
	s.logger.WithFields(map[string]any{"user_hash": logging.UserHash(uid), "dedupe_key": dedupeKey}).Info("presence upserted")
	return &entry.PresenceSnapshot, nil
}

func (s *PresenceService) mapEventID(ctx context.Context, uid string, snapshot *models.PresenceSnapshot) error {
	if snapshot.CalendarID == "" {
		return nil
	}
	head, err := s.calendarRepo.GetCalendar(ctx, uid, snapshot.CalendarID)
	if err != nil {
		return err
	}
	events, ok := head.Content["events"].([]any)
	if !ok {
		return errors.New("calendar events missing")
	}
	for _, raw := range events {
		item, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		startStr, _ := item["start"].(string)
		endStr, _ := item["end"].(string)
		id, _ := item["id"].(string)
		if startStr == "" || endStr == "" {
			continue
		}
		start, err := utils.ParseISOTime(startStr)
		if err != nil {
			continue
		}
		end, err := utils.ParseISOTime(endStr)
		if err != nil {
			continue
		}
		if !snapshot.WhenTS.Before(start) && !snapshot.WhenTS.After(end) {
			snapshot.EventID = id
			if snapshot.LocalTimeRange.Start == "" {
				snapshot.LocalTimeRange.Start = startStr
			}
			if snapshot.LocalTimeRange.End == "" {
				snapshot.LocalTimeRange.End = endStr
			}
			return nil
		}
	}
	return nil
}

func (s *PresenceService) GetCurrent(ctx context.Context, uid string) (*models.PresenceSnapshot, error) {
	return s.repo.GetCurrent(ctx, uid)
}

func (s *PresenceService) ListHistory(ctx context.Context, uid string, since *time.Time, limit int) ([]*models.PresenceHistoryEntry, error) {
	return s.repo.ListHistory(ctx, uid, since, limit)
}
