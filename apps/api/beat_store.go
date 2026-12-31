package main

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/wataruhisano/beat-room/apps/api/internal/db"
)

// beatStore はBeatのDB操作をまとめる。
// どのmethodも、ownerを引数で受け取り、持ち主の確認をSQLの中で行う
type beatStore struct {
	q *db.Queries
}

func newBeatStore(pool *pgxpool.Pool) *beatStore {
	return &beatStore{q: db.New(pool)}
}

func (s *beatStore) create(ctx context.Context, p db.CreateBeatParams) (db.Beat, error) {
	return s.q.CreateBeat(ctx, p)
}

func (s *beatStore) get(ctx context.Context, owner, id uuid.UUID) (db.Beat, error) {
	return notFoundIfNoRows(s.q.GetBeat(ctx, db.GetBeatParams{ID: id, OwnerUserID: owner}))
}

func (s *beatStore) list(ctx context.Context, owner uuid.UUID, archived bool) ([]db.Beat, error) {
	return s.q.ListBeats(ctx, db.ListBeatsParams{OwnerUserID: owner, Archived: archived})
}

func (s *beatStore) update(ctx context.Context, owner, id uuid.UUID, m validBeatMeta) (db.Beat, error) {
	return notFoundIfNoRows(s.q.UpdateBeat(ctx, db.UpdateBeatParams{
		ID:          id,
		OwnerUserID: owner,
		Title:       m.Title,
		Bpm:         m.BPM,
		MusicalKey:  m.MusicalKey,
	}))
}

func (s *beatStore) archive(ctx context.Context, owner, id uuid.UUID) (db.Beat, error) {
	return notFoundIfNoRows(s.q.ArchiveBeat(ctx, db.ArchiveBeatParams{ID: id, OwnerUserID: owner}))
}

func (s *beatStore) restore(ctx context.Context, owner, id uuid.UUID) (db.Beat, error) {
	return notFoundIfNoRows(s.q.RestoreBeat(ctx, db.RestoreBeatParams{ID: id, OwnerUserID: owner}))
}

// notFoundIfNoRows は「0行だった」を errNotFound に変える。
// 他人のBeatも存在しないBeatも、SQLのWHEREで0行になるので同じ404になる
func notFoundIfNoRows(b db.Beat, err error) (db.Beat, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return db.Beat{}, errNotFound
	}
	return b, err
}
