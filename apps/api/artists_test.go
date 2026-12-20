package main

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"
)

// 本物のDBを使うtest。TEST_DATABASE_URLがなければskipする（testdb_test.go）

func kenjiInput() map[string]any {
	return map[string]any{
		"display_name": "Kenji",
		"notes":        "Drakeっぽいのが好き",
		"contacts": []map[string]any{
			{"type": "instagram", "value": "@Kenji_Beats"},
			{"type": "email", "value": "kenji@example.com"},
		},
	}
}

func createArtist(t *testing.T, api *testAPI, token string, body any) artistResponse {
	t.Helper()
	res := api.do(token, http.MethodPost, "/artists", body)
	if res.Status != http.StatusCreated {
		t.Fatalf("create: status = %d, body = %s", res.Status, res.Body)
	}
	var a artistResponse
	res.decode(t, &a)
	return a
}

func listArtists(t *testing.T, api *testAPI, token, query string) []artistSummaryResponse {
	t.Helper()
	res := api.do(token, http.MethodGet, "/artists"+query, nil)
	if res.Status != http.StatusOK {
		t.Fatalf("list: status = %d, body = %s", res.Status, res.Body)
	}
	var l artistListResponse
	res.decode(t, &l)
	return l.Artists
}

func TestCreateAndGetArtist(t *testing.T) {
	api := newTestAPI(t)
	alice := api.newUser()

	created := createArtist(t, api, alice, kenjiInput())

	if created.DisplayName != "Kenji" || len(created.Contacts) != 2 {
		t.Fatalf("created = %+v", created)
	}
	// 正規化され、1件目が主要になっている
	if c := created.Contacts[0]; c.Type != "instagram" || c.Value != "kenji_beats" || !c.IsPrimary {
		t.Errorf("first contact = %+v", c)
	}

	res := api.do(alice, http.MethodGet, "/artists/"+created.ID, nil)
	if res.Status != http.StatusOK {
		t.Fatalf("get: status = %d", res.Status)
	}
	var got artistResponse
	res.decode(t, &got)
	if got.ID != created.ID || len(got.Contacts) != 2 {
		t.Errorf("get = %+v", got)
	}
}

func TestCreateArtistValidation(t *testing.T) {
	api := newTestAPI(t)
	alice := api.newUser()

	res := api.do(alice, http.MethodPost, "/artists", map[string]any{"display_name": " ", "contacts": []any{}})

	if res.Status != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", res.Status)
	}
	var body invalidResponse
	res.decode(t, &body)
	if body.Errors["display_name"] != "required" || body.Errors["contacts"] != "required" {
		t.Errorf("errors = %v", body.Errors)
	}
	if got := listArtists(t, api, alice, ""); len(got) != 0 {
		t.Errorf("invalid artist was saved: %+v", got)
	}
}

// Phase 1のtest「cross-tenant Beat / Artist access denial」と、
// 完了条件「2つのtest account間でdataが混ざらない」
func TestArtistsAreIsolatedBetweenUsers(t *testing.T) {
	api := newTestAPI(t)
	alice := api.newUser()
	bob := api.newUser()
	kenji := createArtist(t, api, alice, kenjiInput())
	path := "/artists/" + kenji.ID

	// Bobの一覧に、AliceのArtistは出ない
	if got := listArtists(t, api, bob, ""); len(got) != 0 {
		t.Errorf("bob sees alice's artists: %+v", got)
	}

	// Bobは、Aliceのidを知っていても読めない・変えられない。存在しないidと同じ404になる
	edited := kenjiInput()
	edited["display_name"] = "hacked"
	attempts := []struct {
		name   string
		method string
		path   string
		body   any
	}{
		{"get", http.MethodGet, path, nil},
		{"update", http.MethodPut, path, edited},
		{"archive", http.MethodPost, path + "/archive", nil},
		{"restore", http.MethodPost, path + "/restore", nil},
	}
	for _, a := range attempts {
		t.Run(a.name, func(t *testing.T) {
			res := api.do(bob, a.method, a.path, a.body)
			if res.Status != http.StatusNotFound {
				t.Errorf("status = %d, want 404", res.Status)
			}
			missing := api.do(bob, a.method, "/artists/"+uuid.NewString()+a.path[len(path):], a.body)
			if missing.Status != res.Status || string(missing.Body) != string(res.Body) {
				t.Errorf("other's artist (%d %s) is distinguishable from a missing one (%d %s)",
					res.Status, res.Body, missing.Status, missing.Body)
			}
		})
	}

	// Aliceのdataは何も変わっていない
	res := api.do(alice, http.MethodGet, path, nil)
	var got artistResponse
	res.decode(t, &got)
	if got.DisplayName != "Kenji" || got.ArchivedAt != nil || len(got.Contacts) != 2 {
		t.Errorf("alice's artist was changed by bob: %+v", got)
	}
}

func TestUpdateArtistReplacesContacts(t *testing.T) {
	api := newTestAPI(t)
	alice := api.newUser()
	kenji := createArtist(t, api, alice, kenjiInput())

	res := api.do(alice, http.MethodPut, "/artists/"+kenji.ID, map[string]any{
		"display_name": "Kenji B",
		"notes":        "",
		"contacts": []map[string]any{
			{"type": "discord", "value": "kenji.prod"},
			{"type": "instagram", "value": "kenji_beats", "is_primary": true},
		},
	})

	if res.Status != http.StatusOK {
		t.Fatalf("status = %d, body = %s", res.Status, res.Body)
	}
	var got artistResponse
	res.decode(t, &got)
	if got.DisplayName != "Kenji B" || got.Notes != "" {
		t.Errorf("fields = %+v", got)
	}
	// emailは消え、主要はinstagramに。主要が先頭に並ぶ
	if len(got.Contacts) != 2 ||
		got.Contacts[0] != (contactResponse{Type: "instagram", Value: "kenji_beats", IsPrimary: true}) ||
		got.Contacts[1] != (contactResponse{Type: "discord", Value: "kenji.prod"}) {
		t.Errorf("contacts = %+v", got.Contacts)
	}
}

// update の途中でDBが失敗したら、何も変わらないこと（transaction）。
// 入力checkを通らない値をstoreに直接渡して、2件目のINSERTを失敗させる
func TestUpdateArtistRollsBackOnFailure(t *testing.T) {
	api := newTestAPI(t)
	alice := api.newUser()
	kenji := createArtist(t, api, alice, kenjiInput())

	store := newArtistStore(testPool(t))
	owner := ownerOf(t, store, kenji.ID)
	duplicate := validContact{Type: "discord", Value: "same.name"}
	_, err := store.update(context.Background(), owner, uuid.MustParse(kenji.ID), validArtist{
		DisplayName: "Changed",
		Contacts:    []validContact{{Type: "discord", Value: "same.name", IsPrimary: true}, duplicate},
	})
	if err == nil {
		t.Fatal("update with duplicate contacts succeeded; want a database error")
	}

	res := api.do(alice, http.MethodGet, "/artists/"+kenji.ID, nil)
	var got artistResponse
	res.decode(t, &got)
	if got.DisplayName != "Kenji" || len(got.Contacts) != 2 || got.Contacts[0].Value != "kenji_beats" {
		t.Errorf("artist changed after a failed update: %+v", got)
	}
}

// ownerOf はtestの中でだけ使う。ArtistのownerをDBから直接読む
func ownerOf(t *testing.T, store *artistStore, artistID string) uuid.UUID {
	t.Helper()
	var owner uuid.UUID
	err := store.pool.QueryRow(context.Background(),
		"SELECT owner_user_id FROM artists WHERE id = $1", artistID).Scan(&owner)
	if err != nil {
		t.Fatal(err)
	}
	return owner
}

// Phase 1のtest「archive hides new-selection candidates」と、復元（Q9）
func TestArchiveAndRestoreArtist(t *testing.T) {
	api := newTestAPI(t)
	alice := api.newUser()
	kenji := createArtist(t, api, alice, kenjiInput())

	res := api.do(alice, http.MethodPost, "/artists/"+kenji.ID+"/archive", nil)
	if res.Status != http.StatusOK {
		t.Fatalf("archive: status = %d", res.Status)
	}
	if got := listArtists(t, api, alice, ""); len(got) != 0 {
		t.Errorf("archived artist is in the normal list: %+v", got)
	}
	archived := listArtists(t, api, alice, "?archived=true")
	if len(archived) != 1 || archived[0].ID != kenji.ID || archived[0].ArchivedAt == nil {
		t.Errorf("archived list = %+v", archived)
	}
	// archiveしても、詳細と連絡先は残っている（物理削除しない）
	if res := api.do(alice, http.MethodGet, "/artists/"+kenji.ID, nil); res.Status != http.StatusOK {
		t.Errorf("archived artist is not readable: %d", res.Status)
	}

	res = api.do(alice, http.MethodPost, "/artists/"+kenji.ID+"/restore", nil)
	if res.Status != http.StatusOK {
		t.Fatalf("restore: status = %d", res.Status)
	}
	if got := listArtists(t, api, alice, ""); len(got) != 1 || got[0].ArchivedAt != nil {
		t.Errorf("restored artist is not back: %+v", got)
	}
}

func TestListArtistsSearchAndSort(t *testing.T) {
	api := newTestAPI(t)
	alice := api.newUser()
	createArtist(t, api, alice, kenjiInput())
	createArtist(t, api, alice, map[string]any{
		"display_name": "mika",
		"contacts":     []map[string]any{{"type": "discord", "value": "mika.prod"}},
	})
	createArtist(t, api, alice, map[string]any{
		"display_name": "Aoi",
		"contacts":     []map[string]any{{"type": "other", "value": "100%_real"}},
	})

	names := func(list []artistSummaryResponse) []string {
		out := make([]string, 0, len(list))
		for _, a := range list {
			out = append(out, a.DisplayName)
		}
		return out
	}
	tests := []struct {
		query string
		want  []string
	}{
		{"", []string{"Aoi", "mika", "Kenji"}},           // 新しい順
		{"?sort=name", []string{"Aoi", "Kenji", "mika"}}, // 名前順（大文字小文字を区別しない）
		{"?q=KEN", []string{"Kenji"}},                    // 表示名、大文字小文字を区別しない
		{"?q=kenji_be", []string{"Kenji"}},               // contactの値
		{"?q=prod", []string{"mika"}},                    // contactの値
		{"?q=%25_", []string{"Aoi"}},                     // %と_は文字として探す
		{"?q=Drake", []string{}},                         // notesは対象外
		{"?q=zzz", []string{}},                           // 該当なし
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			got := names(listArtists(t, api, alice, tt.query))
			if len(got) != len(tt.want) {
				t.Fatalf("names = %v, want %v", got, tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("names = %v, want %v", got, tt.want)
					break
				}
			}
		})
	}

	list := listArtists(t, api, alice, "?q=ken")
	if pc := list[0].PrimaryContact; pc == nil || pc.Type != "instagram" || pc.Value != "kenji_beats" {
		t.Errorf("primary contact = %+v", pc)
	}
}

func TestArtistNotFoundForMalformedID(t *testing.T) {
	api := newTestAPI(t)
	alice := api.newUser()

	if res := api.do(alice, http.MethodGet, "/artists/not-a-uuid", nil); res.Status != http.StatusNotFound {
		t.Errorf("status = %d, want 404", res.Status)
	}
}
