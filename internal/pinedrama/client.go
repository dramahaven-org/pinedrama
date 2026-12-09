// Package pinedrama reads TikTok's public mini-drama catalogue endpoint.
// It indexes title metadata only and never requests playback or episode URLs.
package pinedrama

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"shared/publiccatalog"
)

const endpoint = "https://api16-normal-c-useast1a.tiktokv.com/tiktok/md/mini_drama_center/v1/"

type Client struct {
	HTTP     *http.Client
	Endpoint string
}

type Page struct {
	Titles  []publiccatalog.Title
	Cursor  string
	HasMore bool
}

type envelope struct {
	StatusCode  int    `json:"status_code"`
	StatusMsg   string `json:"status_msg"`
	Cursor      string `json:"cursor"`
	HasMore     bool   `json:"has_more"`
	Collections []struct {
		ID          string      `json:"collection_id_str"`
		NumericID   json.Number `json:"collection_id"`
		Title       string      `json:"title"`
		Description string      `json:"description"`
		Count       int         `json:"num_videos"`
		Categories  string      `json:"categories"`
		LimitedFree *bool       `json:"is_limited_free"`
		Cover       struct {
			URLs []string `json:"url_list"`
		} `json:"cover"`
		LogExtra struct {
			Language string `json:"language_code"`
		} `json:"log_extra"`
	} `json:"collections"`
}

func (c *Client) Fetch(ctx context.Context, cursor string) (Page, error) {
	if c == nil {
		return Page{}, fmt.Errorf("pinedrama: nil client")
	}
	h := c.HTTP
	if h == nil {
		h = &http.Client{Timeout: 25 * time.Second}
	}
	address := c.Endpoint
	if address == "" {
		address = endpoint
	}
	u, err := url.Parse(address)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return Page{}, fmt.Errorf("pinedrama: invalid endpoint")
	}
	q := u.Query()
	q.Set("cursor", cursor)
	q.Set("count", "15")
	q.Set("category_id", "")
	q.Set("scene", "1")
	q.Set("is_validate", "0")
	q.Set("is_preload", "0")
	q.Set("is_mixed_column_page", "false")
	q.Set("is_from_innerfeed_discover", "false")
	q.Set("request_count_in_session", "1")
	q.Set("collection_count_in_session", "0")
	q.Set("displayed_card_count", "0")
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return Page{}, err
	}
	req.Header.Set("User-Agent", "com.ss.android.ttmd.video/48.1.3 (Linux; Android 13; en_US)")
	req.Header.Set("Accept", "application/json")
	resp, err := h.Do(req)
	if err != nil {
		return Page{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Page{}, fmt.Errorf("pinedrama: catalog HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, (4<<20)+1))
	if err != nil {
		return Page{}, err
	}
	if len(body) > 4<<20 {
		return Page{}, fmt.Errorf("pinedrama: catalog response too large")
	}
	var raw envelope
	if err := json.Unmarshal(body, &raw); err != nil {
		return Page{}, fmt.Errorf("pinedrama: decode catalog: %w", err)
	}
	if raw.StatusCode != 0 {
		return Page{}, fmt.Errorf("pinedrama: catalog status %d", raw.StatusCode)
	}
	out := Page{Cursor: raw.Cursor, HasMore: raw.HasMore}
	for _, item := range raw.Collections {
		id := strings.TrimSpace(item.ID)
		if id == "" {
			id = item.NumericID.String()
		}
		if id == "" || strings.TrimSpace(item.Title) == "" || item.Count < 0 {
			return Page{}, fmt.Errorf("pinedrama: invalid catalog item")
		}
		cover := ""
		for _, candidate := range item.Cover.URLs {
			parsed, e := url.Parse(candidate)
			if e == nil && parsed.Scheme == "https" && strings.HasSuffix(parsed.Hostname(), "tiktokcdn.com") {
				cover = candidate
				break
			}
		}
		code := strings.ToLower(strings.TrimSpace(item.LogExtra.Language))
		if code == "" {
			code = "en"
		}
		// Only the public title-level limited-free label is available here. Do not
		// turn it into a guessed count of paid episodes.
		_ = item.LimitedFree
		out.Titles = append(out.Titles, publiccatalog.Title{Provider: "pinedrama", ID: id, Name: strings.TrimSpace(item.Title), Cover: cover, Description: strings.TrimSpace(item.Description), LanguageCode: code, Language: code, Episodes: item.Count})
	}
	if len(out.Titles) == 0 {
		return Page{}, fmt.Errorf("pinedrama: empty catalog page")
	}
	if raw.HasMore && (raw.Cursor == "" || raw.Cursor == cursor) {
		return Page{}, fmt.Errorf("pinedrama: invalid next cursor")
	}
	return out, nil
}

func cursorForInitialRequest() string { return strconv.Itoa(0) }
