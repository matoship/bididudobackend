package repository

import (
	"cloud.google.com/go/firestore"
	"context"
	"time"

	"google.golang.org/api/iterator"

	"github.com/bididudobackend/server/internal/models"
)

type PresenceRepository struct {
	client *firestore.Client
}

func NewPresenceRepository(client *firestore.Client) *PresenceRepository {
	return &PresenceRepository{client: client}
}

func (r *PresenceRepository) currentRef(uid string) *firestore.DocumentRef {
	return r.client.Collection("users").Doc(uid).Collection("presence_current").Doc("snapshot")
}

func (r *PresenceRepository) historyCollection(uid string) *firestore.CollectionRef {
	return r.client.Collection("users").Doc(uid).Collection("presence_history")
}

func (r *PresenceRepository) UpsertPresence(ctx context.Context, snapshot *models.PresenceSnapshot, dedupeKey string) (*models.PresenceHistoryEntry, error) {
	now := time.Now().UTC()
	entry := &models.PresenceHistoryEntry{
		PresenceSnapshot: *snapshot,
		CreatedAt:        now,
		DedupeKey:        dedupeKey,
	}

	historyRef := r.historyCollection(snapshot.UserID).Doc(dedupeKey)
	currentRef := r.currentRef(snapshot.UserID)

	_, err := r.client.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		if err := tx.Set(currentRef, snapshot); err != nil {
			return err
		}
		_, err := tx.Get(historyRef)
		if err == nil {
			return nil
		}
		if !firestore.IsNotFound(err) {
			return err
		}
		if err := tx.Create(historyRef, entry); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return entry, nil
}

func (r *PresenceRepository) GetCurrent(ctx context.Context, uid string) (*models.PresenceSnapshot, error) {
	snap, err := r.currentRef(uid).Get(ctx)
	if err != nil {
		return nil, err
	}
	var current models.PresenceSnapshot
	if err := snap.DataTo(&current); err != nil {
		return nil, err
	}
	return &current, nil
}

func (r *PresenceRepository) ListHistory(ctx context.Context, uid string, since *time.Time, limit int) ([]*models.PresenceHistoryEntry, error) {
	query := r.historyCollection(uid).OrderBy("created_at", firestore.Desc)
	if since != nil {
		query = query.Where("created_at", ">=", since.UTC())
	}
	if limit <= 0 || limit > 200 {
		limit = 200
	}
	query = query.Limit(limit)
	iter := query.Documents(ctx)
	defer iter.Stop()

	var result []*models.PresenceHistoryEntry
	for {
		dsnap, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}
		var entry models.PresenceHistoryEntry
		if err := dsnap.DataTo(&entry); err != nil {
			return nil, err
		}
		result = append(result, &entry)
	}
	return result, nil
}
