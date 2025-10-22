package repository

import (
	"cloud.google.com/go/firestore"
	"context"
	"fmt"
	"time"

	"google.golang.org/api/iterator"

	"github.com/bididudobackend/server/internal/models"
)

type CalendarRepository struct {
	client *firestore.Client
}

func NewCalendarRepository(client *firestore.Client) *CalendarRepository {
	return &CalendarRepository{client: client}
}

func (r *CalendarRepository) calendarHeadRef(uid, calendarID string) *firestore.DocumentRef {
	return r.client.Collection("users").Doc(uid).Collection("calendars").Doc(calendarID)
}

func (r *CalendarRepository) calendarVersionRef(uid, versionDoc string) *firestore.DocumentRef {
	return r.client.Collection("users").Doc(uid).Collection("calendar_versions").Doc(versionDoc)
}

func (r *CalendarRepository) UpsertCalendar(ctx context.Context, uid, calendarID string, content map[string]any) (*models.CalendarHead, error) {
	headRef := r.calendarHeadRef(uid, calendarID)
	now := time.Now().UTC()

	var result *models.CalendarHead
	_, err := r.client.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		headSnap, err := tx.Get(headRef)
		newVersion := int64(1)
		createdAt := now
		if err != nil {
			if !firestore.IsNotFound(err) {
				return err
			}
		} else {
			var existing models.CalendarHead
			if err := headSnap.DataTo(&existing); err != nil {
				return err
			}
			newVersion = existing.Version + 1
			createdAt = existing.CreatedAt
		}

		uniqueID := fmt.Sprintf("%s_v%03d", calendarID, newVersion)
		head := &models.CalendarHead{
			UserID:     uid,
			CalendarID: calendarID,
			Version:    newVersion,
			Content:    content,
			CreatedAt:  createdAt,
			UpdatedAt:  now,
			UniqueID:   uniqueID,
		}

		if err := tx.Set(headRef, head); err != nil {
			return err
		}

		versionRef := r.calendarVersionRef(uid, uniqueID)
		version := &models.CalendarVersion{CalendarHead: *head}
		if err := tx.Create(versionRef, version); err != nil {
			return err
		}

		versionsColl := r.client.Collection("users").Doc(uid).Collection("calendar_versions")
		query := versionsColl.Where("calendar_id", "==", calendarID).OrderBy("version", firestore.Desc)
		iter := tx.Documents(query)
		var docs []*firestore.DocumentSnapshot
		for {
			dsnap, err := iter.Next()
			if err == iterator.Done {
				break
			}
			if err != nil {
				return err
			}
			docs = append(docs, dsnap)
		}

		if len(docs) > 3 {
			for _, doc := range docs[3:] {
				if err := tx.Delete(doc.Ref); err != nil {
					return err
				}
			}
		}

		result = head
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (r *CalendarRepository) GetCalendar(ctx context.Context, uid, calendarID string) (*models.CalendarHead, error) {
	headRef := r.calendarHeadRef(uid, calendarID)
	headSnap, err := headRef.Get(ctx)
	if err != nil {
		return nil, err
	}
	var head models.CalendarHead
	if err := headSnap.DataTo(&head); err != nil {
		return nil, err
	}
	return &head, nil
}

func (r *CalendarRepository) ListVersions(ctx context.Context, uid, calendarID string, limit int) ([]*models.CalendarVersion, error) {
	if limit <= 0 || limit > 3 {
		limit = 3
	}
	versionsColl := r.client.Collection("users").Doc(uid).Collection("calendar_versions")
	query := versionsColl.Where("calendar_id", "==", calendarID).OrderBy("version", firestore.Desc).Limit(limit)
	iter := query.Documents(ctx)
	defer iter.Stop()

	var result []*models.CalendarVersion
	for {
		dsnap, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}
		var version models.CalendarVersion
		if err := dsnap.DataTo(&version); err != nil {
			return nil, err
		}
		result = append(result, &version)
	}
	return result, nil
}

func (r *CalendarRepository) GetVersion(ctx context.Context, uid, versionID string) (*models.CalendarVersion, error) {
	ref := r.calendarVersionRef(uid, versionID)
	snap, err := ref.Get(ctx)
	if err != nil {
		return nil, err
	}
	var version models.CalendarVersion
	if err := snap.DataTo(&version); err != nil {
		return nil, err
	}
	return &version, nil
}
