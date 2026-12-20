package main

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/wataruhisano/beat-room/apps/api/internal/db"
)

// errNotFound は「自分のものとしては存在しない」。他人のものも、存在しないものも同じ扱い（404）
var errNotFound = errors.New("not found")

// artistDetail はArtist 1人と、その連絡先
type artistDetail struct {
	Artist   db.Artist
	Contacts []db.ArtistContact
}

// artistStore はArtistのDB操作をまとめる。
// どのmethodも、ownerを引数で受け取り、持ち主の確認をSQLの中で行う
type artistStore struct {
	pool *pgxpool.Pool
	q    *db.Queries
}

func newArtistStore(pool *pgxpool.Pool) *artistStore {
	return &artistStore{pool: pool, q: db.New(pool)}
}

// rollback はtransactionを取り消す。Commit済みなら何もしない。
// deferで使うので、errorは無視する（Commit済みのときもerrorが返るため）
func rollback(ctx context.Context, tx pgx.Tx) {
	_ = tx.Rollback(ctx)
}

// create はArtistと連絡先を1つのtransactionで作る
func (s *artistStore) create(ctx context.Context, owner uuid.UUID, in validArtist) (artistDetail, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return artistDetail{}, err
	}
	defer rollback(ctx, tx)
	q := s.q.WithTx(tx)

	artist, err := q.CreateArtist(ctx, db.CreateArtistParams{
		OwnerUserID: owner,
		DisplayName: in.DisplayName,
		Notes:       in.Notes,
	})
	if err != nil {
		return artistDetail{}, err
	}
	if err := insertContacts(ctx, q, artist.ID, in.Contacts); err != nil {
		return artistDetail{}, err
	}
	contacts, err := q.ListArtistContacts(ctx, artist.ID)
	if err != nil {
		return artistDetail{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return artistDetail{}, err
	}
	return artistDetail{Artist: artist, Contacts: contacts}, nil
}

// update は表示名・notesを更新し、連絡先をまとめて置き換える（ADR 0016）。
// 自分のArtistでなければ、何も変えずに errNotFound を返す
func (s *artistStore) update(ctx context.Context, owner, id uuid.UUID, in validArtist) (artistDetail, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return artistDetail{}, err
	}
	defer rollback(ctx, tx)
	q := s.q.WithTx(tx)

	artist, err := q.UpdateArtist(ctx, db.UpdateArtistParams{
		ID:          id,
		OwnerUserID: owner,
		DisplayName: in.DisplayName,
		Notes:       in.Notes,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		// 他人のもの・存在しない。deferのrollbackで何も変えずに終わる
		return artistDetail{}, errNotFound
	}
	if err != nil {
		return artistDetail{}, err
	}

	// 連絡先はまとめて置き換える（ADR 0016）
	if err := q.DeleteArtistContacts(ctx, artist.ID); err != nil {
		return artistDetail{}, err
	}

	if err := insertContacts(ctx, q, artist.ID, in.Contacts); err != nil {
		return artistDetail{}, err
	}
	contacts, err := q.ListArtistContacts(ctx, artist.ID)
	if err != nil {
		return artistDetail{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return artistDetail{}, err
	}

	return artistDetail{Artist: artist, Contacts: contacts}, nil
}

func insertContacts(ctx context.Context, q *db.Queries, artistID uuid.UUID, contacts []validContact) error {
	for _, c := range contacts {
		err := q.CreateArtistContact(ctx, db.CreateArtistContactParams{
			ArtistID:  artistID,
			Type:      c.Type,
			Value:     c.Value,
			IsPrimary: c.IsPrimary,
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// get は自分のArtistを1人返す
func (s *artistStore) get(ctx context.Context, owner, id uuid.UUID) (artistDetail, error) {
	artist, err := s.q.GetArtist(ctx, db.GetArtistParams{ID: id, OwnerUserID: owner})
	return s.withContacts(ctx, artist, err)
}

func (s *artistStore) archive(ctx context.Context, owner, id uuid.UUID) (artistDetail, error) {
	artist, err := s.q.ArchiveArtist(ctx, db.ArchiveArtistParams{ID: id, OwnerUserID: owner})
	return s.withContacts(ctx, artist, err)
}

func (s *artistStore) restore(ctx context.Context, owner, id uuid.UUID) (artistDetail, error) {
	artist, err := s.q.RestoreArtist(ctx, db.RestoreArtistParams{ID: id, OwnerUserID: owner})
	return s.withContacts(ctx, artist, err)
}

// withContacts は、持ち主の確認に通ったArtistの連絡先を足す。
// 0件（他人のもの・存在しない）なら errNotFound にする
func (s *artistStore) withContacts(ctx context.Context, artist db.Artist, err error) (artistDetail, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return artistDetail{}, errNotFound
	}
	if err != nil {
		return artistDetail{}, err
	}
	contacts, err := s.q.ListArtistContacts(ctx, artist.ID)
	if err != nil {
		return artistDetail{}, err
	}
	return artistDetail{Artist: artist, Contacts: contacts}, nil
}

// artistListOptions は一覧の条件（ADR 0016）
type artistListOptions struct {
	Archived   bool
	Query      string
	SortByName bool
}

func (s *artistStore) list(ctx context.Context, owner uuid.UUID, opt artistListOptions) ([]db.ListArtistsRow, error) {
	return s.q.ListArtists(ctx, db.ListArtistsParams{
		OwnerUserID: owner,
		Archived:    opt.Archived,
		Pattern:     likePattern(opt.Query),
		SortByName:  opt.SortByName,
	})
}

// likePattern は検索語を「部分一致」のLIKEのpatternにする。空ならnil（検索しない）。
// 検索語に含まれる % と _ は、LIKEでは特別な意味（何でも一致）を持つので、
// 文字そのものとして扱われるよう \ を前に付ける
func likePattern(query string) *string {
	q := strings.TrimSpace(query)
	if q == "" {
		return nil
	}
	escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(q)
	pattern := "%" + escaped + "%"
	return &pattern
}
