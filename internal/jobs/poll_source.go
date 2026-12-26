package jobs

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mmcdole/gofeed"
	"github.com/riverqueue/river"

	"github.com/synrise25/rss-pod/internal/config"
)

type PollSourceArgs struct {
	SourceID string `json:"source_id" river:"unique"`
	RunID    string `json:"run_id"`
	Limit    int    `json:"limit,omitempty"`
}

func (PollSourceArgs) Kind() string { return "poll_source" }

func (PollSourceArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{Queue: "source", MaxAttempts: 5}
}

type PollSourceWorker struct {
	river.WorkerDefaults[PollSourceArgs]
	Pool   *pgxpool.Pool
	Config *config.Config
	River  *river.Client[pgx.Tx]
}

func (w *PollSourceWorker) Work(ctx context.Context, job *river.Job[PollSourceArgs]) error {
	if _, err := w.Pool.Exec(ctx, `
		UPDATE source_runs
		SET status = 'running', started_at = COALESCE(started_at, now()), error = ''
		WHERE id = $1
	`, job.Args.RunID); err != nil {
		return fmt.Errorf("mark source run running: %w", err)
	}

	if err := w.poll(ctx, job.Args); err != nil {
		status := "retrying"
		if job.Attempt >= job.MaxAttempts {
			status = "failed"
		}
		_, updateErr := w.Pool.Exec(ctx, `
			UPDATE source_runs
			SET status = $2, error = $3,
			    completed_at = CASE WHEN $2 = 'failed' THEN now() ELSE NULL END
			WHERE id = $1
		`, job.Args.RunID, status, err.Error())
		if updateErr != nil {
			return fmt.Errorf("%v; update run failure: %w", err, updateErr)
		}
		return err
	}
	return nil
}

func (w *PollSourceWorker) poll(ctx context.Context, args PollSourceArgs) error {
	source, ok := w.Config.Source(args.SourceID)
	if !ok {
		return fmt.Errorf("unknown source %q", args.SourceID)
	}
	if !source.Enabled {
		return fmt.Errorf("source %q is disabled", args.SourceID)
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	parser := gofeed.NewParser()
	parser.Client = &http.Client{Transport: transport, Timeout: 30 * time.Second}
	feed, err := parser.ParseURLWithContext(source.Feed.URL, ctx)
	if err != nil {
		return fmt.Errorf("fetch feed: %w", err)
	}
	configuredLimit := w.Config.EffectiveLimits(source).MaxFeedItemsPerRun
	if args.Limit > 0 && args.Limit < configuredLimit {
		configuredLimit = args.Limit
	}
	// The filter runs before the per-run limit, so a feed that carries many
	// articles the source does not want never spends that budget on them.
	filter, err := source.Filter.Compile()
	if err != nil {
		return fmt.Errorf("compile source %s filter: %w", source.ID, err)
	}
	items := filterFeedItems(feed.Items, filter)
	limit := min(len(items), configuredLimit)
	generation := w.Config.EffectiveGeneration(source)
	dialogue := w.Config.DialogueProfiles[generation.DialogueProfile]

	tx, err := w.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	ignored, err := ignoredFeedItemIDs(ctx, tx, source.ID)
	if err != nil {
		return err
	}
	itemsNew := 0
	itemsExisting := 0
	for _, item := range items[:limit] {
		externalID := feedItemID(source.ID, item)
		if _, skip := ignored[externalID]; skip {
			// Deleted by an operator, and not meant to be generated again.
			itemsExisting++
			continue
		}
		insertPublishedAt := feedItemPublishedAt(item, feed)
		ownPublishedAt := feedItemOwnPublishedAt(item)
		var feedItemID int64
		err = tx.QueryRow(ctx, `
			INSERT INTO feed_items (
			    source_id, external_id, title, link, description, content, published_at
			) VALUES ($1, $2, $3, $4, $5, $6, COALESCE($7, now()))
			ON CONFLICT (source_id, external_id) DO NOTHING
			RETURNING id
		`, source.ID, externalID, item.Title, item.Link, item.Description, item.Content, insertPublishedAt).Scan(&feedItemID)
		if errors.Is(err, pgx.ErrNoRows) {
			itemsExisting++
			err = tx.QueryRow(ctx, `
				UPDATE feed_items
				SET title = $3,
				    link = $4,
				    description = $5,
				    content = $6,
				    published_at = COALESCE($7, feed_items.published_at, now())
				WHERE source_id = $1 AND external_id = $2
				RETURNING id
			`, source.ID, externalID, item.Title, item.Link, item.Description, item.Content, ownPublishedAt).Scan(&feedItemID)
		} else if err == nil {
			itemsNew++
		}
		if err != nil {
			return fmt.Errorf("store feed item: %w", err)
		}

		episodeID := uuid.New()
		var insertedEpisodeID string
		err = tx.QueryRow(ctx, `
			INSERT INTO episodes (id, source_id, feed_item_id, title, status)
			VALUES ($1, $2, $3, $4, 'queued')
			ON CONFLICT (feed_item_id) DO NOTHING
			RETURNING id::text
		`, episodeID, source.ID, feedItemID, item.Title).Scan(&insertedEpisodeID)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("create episode: %w", err)
		}
		if err == nil {
			if _, err := tx.Exec(ctx, `
				INSERT INTO episode_dialogues (episode_id, profile_id, rate, volume, pitch)
				VALUES ($1, $2, $3, $4, $5)
			`, insertedEpisodeID, generation.DialogueProfile,
				dialogue.Rate, dialogue.Volume, dialogue.Pitch); err != nil {
				return fmt.Errorf("store episode dialogue: %w", err)
			}
			for position, speaker := range dialogue.Speakers {
				voice, err := config.ParseSpeakerVoice(speaker.Voice)
				if err != nil {
					return fmt.Errorf("resolve episode speaker %s voice: %w", speaker.ID, err)
				}
				providerVoice := voice.Voice
				if voice.Talker != "" {
					providerVoice += ":" + voice.Talker
				}
				if _, err := tx.Exec(ctx, `
					INSERT INTO episode_speakers (episode_id, position, speaker_id, name, role, tts_service, voice)
					VALUES ($1, $2, $3, $4, $5, $6, $7)
				`, insertedEpisodeID, position, speaker.ID, speaker.Name, speaker.Role, voice.Service, providerVoice); err != nil {
					return fmt.Errorf("store episode speaker: %w", err)
				}
			}
			// A poll-only source only discovers content. Its episodes stay queued
			// until a listener starts generation from the player or the CLI.
			if !source.PollOnly {
				if _, err := w.River.InsertTx(ctx, tx, ResolveContentArgs{EpisodeID: insertedEpisodeID}, nil); err != nil {
					return fmt.Errorf("enqueue content resolution: %w", err)
				}
			}
		}
	}
	if _, err := tx.Exec(ctx, `
		UPDATE source_runs
		SET status = 'completed', items_found = $2, items_new = $3,
		    items_existing = $4, error = '', completed_at = now()
		WHERE id = $1
	`, args.RunID, limit, itemsNew, itemsExisting); err != nil {
		return fmt.Errorf("complete source run: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit source run: %w", err)
	}
	return nil
}

// ignoredFeedItemIDs loads the external IDs an operator deleted for this source
// so a poll can skip them without storing them again.
func ignoredFeedItemIDs(ctx context.Context, tx pgx.Tx, sourceID string) (map[string]struct{}, error) {
	rows, err := tx.Query(ctx, `SELECT external_id FROM ignored_feed_items WHERE source_id = $1`, sourceID)
	if err != nil {
		return nil, fmt.Errorf("query ignored feed items: %w", err)
	}
	defer rows.Close()
	ignored := make(map[string]struct{})
	for rows.Next() {
		var externalID string
		if err := rows.Scan(&externalID); err != nil {
			return nil, fmt.Errorf("scan ignored feed item: %w", err)
		}
		ignored[externalID] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate ignored feed items: %w", err)
	}
	return ignored, nil
}

// filterFeedItems keeps the items a source filter accepts, in feed order, so a
// filtered poll still sees the newest wanted articles first. Length rules read
// the same plain text the content pipeline resolves: content falling back to
// description, with markup removed.
func filterFeedItems(items []*gofeed.Item, filter config.ItemFilter) []*gofeed.Item {
	kept := make([]*gofeed.Item, 0, len(items))
	for _, item := range items {
		body := item.Content
		if strings.TrimSpace(body) == "" {
			body = item.Description
		}
		if filter.Accept(config.FilterItem{Title: item.Title, Content: htmlToText(body)}) {
			kept = append(kept, item)
		}
	}
	return kept
}

// feedItemPublishedAt resolves the timestamp a newly stored item is dated by. An
// item that carries no date of its own falls back to the channel date, which
// gofeed exposes as the feed's UpdatedParsed (lastBuildDate in RSS, updated in
// Atom), so the player's time window never drops an article for having no
// timestamp. When even the channel has none the caller stores NULL and the
// database dates the row at its discovery time instead.
//
// Only the first insert may use the channel fallback: the build date moves on
// every poll, so an item that is already stored must not be re-dated with it.
func feedItemPublishedAt(item *gofeed.Item, feed *gofeed.Feed) *time.Time {
	if own := feedItemOwnPublishedAt(item); own != nil {
		return own
	}
	return feed.UpdatedParsed
}

// feedItemOwnPublishedAt resolves the date the item itself carries, ignoring the
// channel. Re-polling updates an existing row with this value only, so a feed
// whose channel date is rebuilt on every fetch keeps the timestamps it already
// published instead of having the whole list re-timed each run.
func feedItemOwnPublishedAt(item *gofeed.Item) *time.Time {
	if item.PublishedParsed != nil {
		return item.PublishedParsed
	}
	if item.UpdatedParsed != nil {
		return item.UpdatedParsed
	}
	return nil
}

func feedItemID(sourceID string, item *gofeed.Item) string {
	if item.GUID != "" {
		return item.GUID
	}
	if item.Link != "" {
		return item.Link
	}
	sum := sha256.Sum256([]byte(sourceID + "\x00" + item.Title + "\x00" + item.Published))
	return "sha256:" + hex.EncodeToString(sum[:])
}
