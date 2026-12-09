package pinedrama

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"shared/publiccatalog"
)

const provider = "pinedrama"

// Sync walks scene=all sequentially, respecting its opaque cursor. A partial
// pass keeps cached titles and never marks unseen titles inactive.
func Sync(ctx context.Context, store *publiccatalog.Store, client *Client, pace time.Duration, log *slog.Logger) error {
	run := fmt.Sprintf("%d", time.Now().UnixNano())
	state := publiccatalog.Discovery{Status: "running", SourceURL: endpoint, Language: "en", CountBasis: "discovered-ids"}
	if err := store.SetDiscovery(ctx, provider, state); err != nil {
		return err
	}
	cursor := cursorForInitialRequest()
	seenCursor := map[string]bool{}
	pages, indexed := 0, 0
	for pages < 5000 {
		page, err := client.Fetch(ctx, cursor)
		if err != nil {
			state.Status = "partial"
			state.Error = "Public catalog refresh incomplete; cached titles remain available"
			state.PagesDone = pages
			state.ImportedTotal = indexed
			_ = store.SetDiscovery(context.WithoutCancel(ctx), provider, state)
			return fmt.Errorf("pinedrama discovery page %d: %w", pages+1, err)
		}
		if err := store.Put(ctx, run, page.Titles); err != nil {
			return err
		}
		pages++
		indexed, err = store.CountRun(ctx, provider, run)
		if err != nil {
			return err
		}
		state.PagesDone, state.ImportedTotal = pages, indexed
		if err := store.SetDiscovery(ctx, provider, state); err != nil {
			return err
		}
		if log != nil && pages%10 == 0 {
			log.Info("pinedrama catalog progress", "pages", pages, "titles", indexed)
		}
		if !page.HasMore {
			break
		}
		if seenCursor[page.Cursor] {
			return fmt.Errorf("pinedrama: repeated cursor")
		}
		seenCursor[page.Cursor] = true
		cursor = page.Cursor
		if pace > 0 {
			t := time.NewTimer(pace)
			select {
			case <-ctx.Done():
				t.Stop()
				return ctx.Err()
			case <-t.C:
			}
		}
	}
	if pages == 5000 {
		return fmt.Errorf("pinedrama: pagination safety limit reached")
	}
	if indexed == 0 {
		return fmt.Errorf("pinedrama: catalog returned no titles")
	}
	if err := store.RetireMissing(ctx, provider, run); err != nil {
		return err
	}
	state.Status, state.Error, state.ExpectedTotal = "complete", "", indexed
	state.LastCompletedAt = time.Now().UTC().Format(time.RFC3339)
	return store.SetDiscovery(ctx, provider, state)
}
