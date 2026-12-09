package pinedrama

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"shared/publiccatalog"
)

func TestSyncUsesOpaqueCursorAndRetiresOnlyAfterCleanEnd(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		cursor := r.URL.Query().Get("cursor")
		w.Header().Set("Content-Type", "application/json")
		if cursor == "0" {
			_, _ = w.Write([]byte(`{"status_code":0,"cursor":"next-token","has_more":true,"collections":[{"collection_id_str":"7702295676901889045","title":"One","num_videos":42}]}`))
			return
		}
		if cursor != "next-token" {
			t.Errorf("unexpected cursor %q", cursor)
		}
		_, _ = w.Write([]byte(`{"status_code":0,"cursor":"","has_more":false,"collections":[{"collection_id_str":"7702295676901889046","title":"Two","num_videos":30}]}`))
	}))
	defer server.Close()
	store, err := publiccatalog.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	client := &Client{HTTP: server.Client(), Endpoint: server.URL}
	if err := Sync(context.Background(), store, client, 0, nil); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("got %d requests, want 2", calls)
	}
	state := store.Discovery(context.Background(), provider)
	if state.Status != "complete" || state.ImportedTotal != 2 || state.ExpectedTotal != 2 {
		t.Fatalf("unexpected discovery state: %#v", state)
	}
	for _, id := range []string{"7702295676901889045", "7702295676901889046"} {
		if _, ok, err := store.GetTitle(context.Background(), provider, id); err != nil || !ok {
			t.Fatalf("title %s missing: found=%v err=%v", id, ok, err)
		}
	}
}

func TestTitleDetailDoesNotClaimPlaybackOrPremiumCounts(t *testing.T) {
	store, err := publiccatalog.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.Put(context.Background(), "fixture-run", []publiccatalog.Title{{Provider: provider, ID: "7702295676901889045", Name: "Fixture title", Episodes: 42}}); err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRecorder()
	publiccatalog.Handler(store).ServeHTTP(r, httptest.NewRequest(http.MethodGet, "/pinedrama/v1/dramas/7702295676901889045", nil))
	if r.Code != http.StatusOK {
		t.Fatalf("detail status %d: %s", r.Code, r.Body.String())
	}
	var detail map[string]any
	if err := json.Unmarshal(r.Body.Bytes(), &detail); err != nil {
		t.Fatal(err)
	}
	if detail["chapterCount"] != float64(42) || detail["playback"] != "unknown" || detail["premiumEpisodeCount"] != float64(0) {
		t.Fatalf("unexpected metadata-only detail: %#v", detail)
	}
}
