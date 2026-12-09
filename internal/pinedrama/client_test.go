package pinedrama

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFetchMapsPublicCollectionMetadata(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("scene") != "1" || r.URL.Query().Get("count") != "15" || r.URL.Query().Get("cursor") != "0" {
			t.Errorf("unexpected paging query: %v", r.URL.Query())
		}
		if !strings.Contains(r.Header.Get("User-Agent"), "ttmd.video") {
			t.Errorf("missing app user agent")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status_code":0,"cursor":"normal:1:22","has_more":true,"collections":[{"collection_id_str":"12345","title":"A Public Story","num_videos":42,"categories":"Revenge, CEO","is_limited_free":true,"cover":{"url_list":["https://p16-common-sign.tiktokcdn.com/path/cover.jpeg?sig=private"]},"log_extra":{"language_code":"en"}}]}`))
	}))
	defer server.Close()

	page, err := (&Client{HTTP: server.Client(), Endpoint: server.URL}).Fetch(context.Background(), "0")
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Titles) != 1 || page.Cursor != "normal:1:22" || !page.HasMore {
		t.Fatalf("unexpected page: %#v", page)
	}
	title := page.Titles[0]
	if title.Provider != "pinedrama" || title.ID != "12345" || title.Name != "A Public Story" || title.Episodes != 42 || title.LanguageCode != "en" {
		t.Fatalf("unexpected title metadata: %#v", title)
	}
	if !strings.HasPrefix(title.Cover, "https://p16-common-sign.tiktokcdn.com/") {
		t.Fatalf("cover URL was not validated: %q", title.Cover)
	}
}

func TestFetchRejectsNonSuccessAndEmptyPage(t *testing.T) {
	for _, tc := range []struct {
		name   string
		body   string
		status int
	}{
		{name: "upstream status", body: `{"status_code":8,"status_msg":"login expired"}`, status: http.StatusOK},
		{name: "empty page", body: `{"status_code":0,"collections":[]}`, status: http.StatusOK},
		{name: "http error", body: `{}`, status: http.StatusBadGateway},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer server.Close()
			if _, err := (&Client{HTTP: server.Client(), Endpoint: server.URL}).Fetch(context.Background(), "0"); err == nil {
				t.Fatal("expected failure")
			}
		})
	}
}
