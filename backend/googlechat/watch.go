package googlechat

import (
	"context"
	"errors"
	"math/rand/v2"
	"net/url"
	"time"
)

const (
	watchInterval = time.Second
	watchOverlap  = 2 * time.Second
)

// Watch emits messages from one conversation until it closes. A short overlap
// handles equal timestamps and messages made visible slightly out of order.
func (s *Service) Watch(ctx context.Context, space string, since time.Time, emit func([]Message) bool) {
	if !s.Connected() || !spaceName.MatchString(space) || since.IsZero() {
		return
	}
	seen := make(map[string]time.Time)
	delay := watchInterval
	for ctx.Err() == nil {
		cursor := since.Add(-watchOverlap)
		for name, at := range seen {
			if at.Before(cursor) {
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

func (s *Service) poll(ctx context.Context, space string, since, cursor time.Time, seen map[string]time.Time, emit func([]Message) bool) (time.Time, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	query := url.Values{
		"orderBy": {"createTime asc"},
		"filter":  {`createTime > "` + cursor.UTC().Format(time.RFC3339Nano) + `"`},
	}
	page := ""
	for {
		batch, err := s.listMessages(ctx, space, page, query)
		if err != nil {
			return since, err
		}
		fresh := make([]Message, 0, len(batch.Items))
		for _, message := range batch.Items {
			if _, duplicate := seen[message.Name]; message.Name == "" || duplicate {
				continue
			}
			seen[message.Name] = message.CreateTime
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
