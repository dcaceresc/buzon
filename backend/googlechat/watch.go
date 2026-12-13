package googlechat

import (
	"context"
	"errors"
	"math/rand/v2"
	"net/url"
	"slices"
	"time"
)

const (
	watchInterval = time.Second
	watchOverlap  = 2 * time.Second
)

type watchedMessage struct {
	created          time.Time
	updated, deleted time.Time
	reactions        []ReactionSummary
}

// Watch emits new messages and reaction changes within the recent overlap.
// The overlap also handles equal timestamps and messages arriving out of order.
func (s *Service) Watch(ctx context.Context, space string, since time.Time, emit func([]Message) bool) {
	if !s.Connected() || !spaceName.MatchString(space) || since.IsZero() {
		return
	}
	seen := make(map[string]watchedMessage)
	delay := watchInterval
	for ctx.Err() == nil {
		cursor := since.Add(-watchOverlap)
		for name, message := range seen {
			if !message.created.After(cursor) {
				delete(seen, name)
			}
		}
		next, err := s.poll(ctx, space, since, cursor, seen, emit)
		since = next
		switch {
		case errors.Is(err, ErrAccess), errors.Is(err, ErrScope), errors.Is(err, ErrAppConfig), errors.Is(err, ErrRejected), errors.Is(err, context.Canceled):
			return
		case err != nil:
			delay = min(2*delay, time.Minute)
		default:
			delay = watchInterval
		}
		wait := delay
		if err != nil {
			wait += time.Duration(rand.IntN(1001)) * time.Millisecond
			var response *ResponseError
			if errors.As(err, &response) {
				wait = max(wait, response.RetryAfter)
			}
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func (s *Service) poll(ctx context.Context, space string, since, cursor time.Time, seen map[string]watchedMessage, emit func([]Message) bool) (time.Time, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	query := messageWatchQuery(cursor)
	query.Set("showDeleted", "true")
	page := ""
	for {
		batch, err := s.listMessages(ctx, space, page, query)
		if err != nil {
			return since, err
		}
		fresh := make([]Message, 0, len(batch.Items))
		for _, message := range batch.Items {
			if message.Name == "" {
				continue
			}
			if previous, ok := seen[message.Name]; ok && previous.updated.Equal(message.LastUpdateTime) && previous.deleted.Equal(message.DeleteTime) && slices.Equal(previous.reactions, message.Reactions) {
				continue
			}
			seen[message.Name] = watchedMessage{created: message.CreateTime, updated: message.LastUpdateTime, deleted: message.DeleteTime, reactions: slices.Clone(message.Reactions)}
			if message.CreateTime.After(since) {
				since = message.CreateTime
			}
			fresh = append(fresh, message)
		}
		if len(fresh) > 0 && !emit(fresh) {
			return since, context.Canceled
		}
		if batch.Next == "" {
			return since, nil
		}
		if batch.Next == page {
			return since, ErrNetwork
		}
		page = batch.Next
	}
}

func messageWatchQuery(after time.Time) url.Values {
	return url.Values{
		"orderBy": {"createTime asc"},
		"filter":  {`createTime > "` + after.UTC().Format(time.RFC3339Nano) + `"`},
	}
}
