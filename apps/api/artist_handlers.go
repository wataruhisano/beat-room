package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/wataruhisano/beat-room/apps/api/internal/db"
)

// maxArtistBody はArtistのrequest bodyの上限。notes 2,000文字と複数のcontactに十分な大きさ
const maxArtistBody = 64 << 10 // 64KiB

type artistHandlers struct {
	store *artistStore
}

// --- responseの形 ---

type contactResponse struct {
	Type      db.ContactType `json:"type"`
	Value     string         `json:"value"`
	IsPrimary bool           `json:"is_primary"`
}

type artistResponse struct {
	ID          string            `json:"id"`
	DisplayName string            `json:"display_name"`
	Notes       string            `json:"notes"`
	ArchivedAt  *time.Time        `json:"archived_at"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	Contacts    []contactResponse `json:"contacts"`
}

type primaryContactResponse struct {
	Type  db.ContactType `json:"type"`
	Value string         `json:"value"`
}

type artistSummaryResponse struct {
	ID             string                  `json:"id"`
	DisplayName    string                  `json:"display_name"`
	ArchivedAt     *time.Time              `json:"archived_at"`
	CreatedAt      time.Time               `json:"created_at"`
	PrimaryContact *primaryContactResponse `json:"primary_contact"`
}

type artistListResponse struct {
	Artists []artistSummaryResponse `json:"artists"`
}

type invalidResponse struct {
	Status string      `json:"status"`
	Errors fieldErrors `json:"errors,omitempty"`
}

func toArtistResponse(d artistDetail) artistResponse {
	contacts := make([]contactResponse, 0, len(d.Contacts))
	for _, c := range d.Contacts {
		contacts = append(contacts, contactResponse{Type: c.Type, Value: c.Value, IsPrimary: c.IsPrimary})
	}
	return artistResponse{
		ID:          d.Artist.ID.String(),
		DisplayName: d.Artist.DisplayName,
		Notes:       d.Artist.Notes,
		ArchivedAt:  d.Artist.ArchivedAt,
		CreatedAt:   d.Artist.CreatedAt,
		UpdatedAt:   d.Artist.UpdatedAt,
		Contacts:    contacts,
	}
}

// --- handler ---

// GET /artists?q=&sort=created|name&archived=true
func (h artistHandlers) list(w http.ResponseWriter, r *http.Request) {
	owner, ok := ownerFrom(w, r)
	if !ok {
		return
	}
	query := r.URL.Query()
	rows, err := h.store.list(r.Context(), owner, artistListOptions{
		Archived:   query.Get("archived") == "true",
		Query:      query.Get("q"),
		SortByName: query.Get("sort") == "name",
	})
	if err != nil {
		serverError(w, r, "list artists", err)
		return
	}

	res := artistListResponse{Artists: make([]artistSummaryResponse, 0, len(rows))}
	for _, row := range rows {
		item := artistSummaryResponse{
			ID:          row.ID.String(),
			DisplayName: row.DisplayName,
			ArchivedAt:  row.ArchivedAt,
			CreatedAt:   row.CreatedAt,
		}
		if row.PrimaryContactType != nil && row.PrimaryContactValue != nil {
			item.PrimaryContact = &primaryContactResponse{Type: *row.PrimaryContactType, Value: *row.PrimaryContactValue}
		}
		res.Artists = append(res.Artists, item)
	}
	writeJSON(w, r, http.StatusOK, res)
}

// POST /artists
func (h artistHandlers) create(w http.ResponseWriter, r *http.Request) {
	owner, ok := ownerFrom(w, r)
	if !ok {
		return
	}
	in, ok := decodeArtist(w, r)
	if !ok {
		return
	}
	d, err := h.store.create(r.Context(), owner, in)
	if err != nil {
		serverError(w, r, "create artist", err)
		return
	}
	writeJSON(w, r, http.StatusCreated, toArtistResponse(d))
}

// GET /artists/{id}
func (h artistHandlers) get(w http.ResponseWriter, r *http.Request) {
	h.withArtist(w, r, "get artist", h.store.get)
}

// POST /artists/{id}/archive
func (h artistHandlers) archive(w http.ResponseWriter, r *http.Request) {
	h.withArtist(w, r, "archive artist", h.store.archive)
}

// POST /artists/{id}/restore
func (h artistHandlers) restore(w http.ResponseWriter, r *http.Request) {
	h.withArtist(w, r, "restore artist", h.store.restore)
}

// PUT /artists/{id}
func (h artistHandlers) update(w http.ResponseWriter, r *http.Request) {
	owner, ok := ownerFrom(w, r)
	if !ok {
		return
	}
	id, ok := artistIDFrom(w, r)
	if !ok {
		return
	}
	in, ok := decodeArtist(w, r)
	if !ok {
		return
	}
	d, err := h.store.update(r.Context(), owner, id, in)
	if errors.Is(err, errNotFound) {
		notFound(w, r)
		return
	}
	if err != nil {
		serverError(w, r, "update artist", err)
		return
	}
	writeJSON(w, r, http.StatusOK, toArtistResponse(d))
}

// withArtist は「URLのidのArtistに1つ操作をして、結果を返す」handlerの共通部分
func (h artistHandlers) withArtist(
	w http.ResponseWriter, r *http.Request, action string,
	op func(ctx context.Context, owner, id uuid.UUID) (artistDetail, error),
) {
	owner, ok := ownerFrom(w, r)
	if !ok {
		return
	}
	id, ok := artistIDFrom(w, r)
	if !ok {
		return
	}
	d, err := op(r.Context(), owner, id)
	if errors.Is(err, errNotFound) {
		notFound(w, r)
		return
	}
	if err != nil {
		serverError(w, r, action, err)
		return
	}
	writeJSON(w, r, http.StatusOK, toArtistResponse(d))
}

// --- 共通の部品 ---

// ownerFrom はwithAuthがcontextに入れたusers.idを取り出す。
// 「誰として」はここからしか取らない（URLやbodyからは取らない）
func ownerFrom(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, ok := userIDFrom(r.Context())
	if !ok {
		loggerFrom(r.Context()).Error("handler called without authentication")
		writeJSON(w, r, http.StatusInternalServerError, statusResponse{Status: "error"})
		return uuid.Nil, false
	}
	return id, true
}

// artistIDFrom はURLの{id}を読む。UUIDの形でなければ、存在しないものとして404にする
func artistIDFrom(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		notFound(w, r)
		return uuid.Nil, false
	}
	return id, true
}

// decodeArtist はbodyのJSONを読み、検証と正規化をする。だめなら400を返す
func decodeArtist(w http.ResponseWriter, r *http.Request) (validArtist, bool) {
	var in artistInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxArtistBody)).Decode(&in); err != nil {
		writeJSON(w, r, http.StatusBadRequest, invalidResponse{Status: "invalid_json"})
		return validArtist{}, false
	}
	v, errs := validateArtist(in)
	if errs != nil {
		writeJSON(w, r, http.StatusBadRequest, invalidResponse{Status: "invalid", Errors: errs})
		return validArtist{}, false
	}
	return v, true
}

func notFound(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, r, http.StatusNotFound, statusResponse{Status: "not_found"})
}

func serverError(w http.ResponseWriter, r *http.Request, action string, err error) {
	loggerFrom(r.Context()).Error(action, "error", err)
	writeJSON(w, r, http.StatusInternalServerError, statusResponse{Status: "error"})
}
