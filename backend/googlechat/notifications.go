package googlechat

import (
	"context"
	"errors"
	"net/url"
	"path/filepath"
	"slices"
	"time"
)

const NotificationInterval = 30 * time.Second

// Check overlapping results for late messages and messages with equal timestamps.
const notificationOverlap = time.Minute

// NotificationPoller tracks incoming messages across linked Chat accounts for
// one app session. Poll calls are serialized by the caller.
type NotificationPoller struct {
	started    time.Time
	discovered bool
	accounts   map[string]*notificationAccount
	discover   func() (*Service, []Account, error)
	open       func(context.Context, string, string) (*Service, error)
}

type notificationAccount struct {
	since   time.Time
	service *Service
	spaces  map[string]*notificationSpace
	retry   notificationRetry
}

type notificationSpace struct {
	cursor  time.Time
	checked time.Time
	seen    map[string]time.Time
	retry   notificationRetry
}

type Notification struct {
	AccountID string
	Space     string
	Message   string
	Created   time.Time
	Silent    bool
}

type notificationRetry struct {
	delay time.Duration
	after time.Time
}

func (r *notificationRetry) failed(err error) {
	r.delay = min(8*NotificationInterval, max(NotificationInterval, 2*r.delay))
	wait := r.delay
	var response *ResponseError
	if errors.As(err, &response) {
		wait = max(wait, response.RetryAfter)
	}
	r.after = time.Now().Add(wait)
}

func NewNotificationPoller(started time.Time) *NotificationPoller {
	return &NotificationPoller{
		started: started, accounts: make(map[string]*notificationAccount),
		discover: discoverNotificationAccounts, open: OpenAccount,
	}
}

func discoverNotificationAccounts() (*Service, []Account, error) {
	path, err := filepath.Abs(ClientPath())
	if err != nil {
		return nil, nil, ErrClient
	}
	service, err := openClient(path)
	if err != nil {
		return nil, nil, err
	}
	accounts, err := service.Accounts()
	return service, accounts, err
}

// Poll counts newly received messages across accounts. The poller keeps
// message identifiers for deduplication.
func (p *NotificationPoller) Poll(ctx context.Context) int {
	return len(p.PollMessages(ctx))
}

func (p *NotificationPoller) PollMessages(ctx context.Context) []Notification {
	if ctx.Err() != nil {
		return nil
	}
	client, accounts, err := p.discover()
	if err != nil {
		return nil
	}
	active := make(map[string]bool, len(accounts))
	since := time.Now()
	if !p.discovered {
		since = p.started
		p.discovered = true
	}
	var incoming []Notification
	for _, account := range accounts {
		if ctx.Err() != nil {
			return incoming
		}
		active[account.ID] = true
		state := p.accounts[account.ID]
		if state == nil || (state.service != nil && state.service.ClientFile() != client.ClientFile()) {
			state = &notificationAccount{since: since, spaces: make(map[string]*notificationSpace)}
			p.accounts[account.ID] = state
		}
		if time.Now().Before(state.retry.after) {
			continue
		}
		if state.service == nil {
			service, err := p.open(ctx, client.ClientFile(), account.ID)
			if err != nil || !service.Connected() {
				state.retry.failed(err)
				continue
			}
			state.service = service
		}
		messages, err := state.poll(ctx, account.ID)
		incoming = append(incoming, messages...)
		if err != nil {
			state.retry.failed(err)
			if errors.Is(err, ErrAccess) || errors.Is(err, ErrScope) {
				// Reload the saved grant on the next attempt after reauthorization.
				state.service = nil
			}
		} else {
			state.retry = notificationRetry{}
		}
	}
	for id := range p.accounts {
		if !active[id] {
			delete(p.accounts, id)
		}
	}
	return incoming
}

func (a *notificationAccount) poll(ctx context.Context, accountID string) ([]Notification, error) {
	self := a.service.CurrentUser(ctx)
	if self == "" {
		return nil, ErrNetwork
	}
	spaces, err := a.service.notificationSpaces(ctx)
	if err != nil {
		return nil, err
	}
	active := make(map[string]bool, len(spaces))
	var incoming []Notification
	for _, space := range spaces {
		if ctx.Err() != nil {
			return incoming, ctx.Err()
		}
		if !spaceName.MatchString(space.Name) || active[space.Name] {
			continue
		}
		active[space.Name] = true
		state := a.spaces[space.Name]
		if state == nil {
			state = &notificationSpace{cursor: a.since}
			a.spaces[space.Name] = state
		}
		if time.Now().Before(state.retry.after) {
			continue
		}
		activity := space.LastActiveTime
		if !activity.IsZero() && (!activity.After(a.since) ||
			(!activity.After(state.cursor) && state.checked.Sub(activity) >= notificationOverlap)) {
			continue
		}
		messages, err := state.poll(ctx, a.service, accountID, space.Name, self, a.since)
		if errors.Is(err, ErrQuota) {
			return incoming, err
		}
		if err != nil {
			state.retry.failed(err)
			continue
		}
		state.retry = notificationRetry{}
		if len(messages) > 0 && a.service.CanSyncReadState() {
			if read, err := a.service.ReadState(ctx, space.Name, ""); err == nil {
				messages = slices.DeleteFunc(messages, func(message Notification) bool { return !message.Created.After(read.LastReadTime) })
			}
		}
		if len(messages) > 0 && PreviewEnabled() {
			if settings, err := a.service.NotificationSettings(ctx, space.Name); err == nil && (settings.MuteSetting == "MUTED" || settings.NotificationSetting == "OFF") {
				for i := range messages {
					messages[i].Silent = true
				}
			}
		}
		incoming = append(incoming, messages...)
	}
	for name := range a.spaces {
		if !active[name] {
			delete(a.spaces, name)
		}
	}
	return incoming, nil
}

type notificationSpaceInfo struct {
	Name           string
	LastActiveTime time.Time
}

func (s *Service) notificationSpaces(ctx context.Context) ([]notificationSpaceInfo, error) {
	query := url.Values{"fields": {"spaces(name,lastActiveTime),nextPageToken"}}
	var spaces []notificationSpaceInfo
	pages := make(map[string]bool)
	for page := ""; ; {
		var data struct {
			Spaces        []notificationSpaceInfo
			NextPageToken string
		}
		if err := s.get(ctx, "spaces", page, query, &data); err != nil {
			return nil, err
		}
		spaces = append(spaces, data.Spaces...)
		if data.NextPageToken == "" {
			return spaces, nil
		}
		if pages[data.NextPageToken] {
			return nil, ErrNetwork
		}
		page = data.NextPageToken
		pages[page] = true
	}
}

func (s *notificationSpace) poll(ctx context.Context, service *Service, accountID, space, self string, started time.Time) ([]Notification, error) {
	cursor := s.cursor
	from := cursor.Add(-notificationOverlap)
	if from.Before(started) {
		from = started
	}
	query := messageWatchQuery(from)
	query.Set("fields", "messages(name,createTime,sender(name)),nextPageToken")
	// Commit the cursor only after reading all pages. Failed pages can then
	// be retried without losing messages from an incomplete pass.
	seen := make(map[string]time.Time)
	pages := make(map[string]bool)
	var incoming []Notification
	for page := ""; ; {
		batch, err := service.listMessages(ctx, space, page, query)
		if err != nil {
			return nil, err
		}
		for _, msg := range batch.Items {
			if msg.Name == "" || !msg.CreateTime.After(from) {
				continue
			}
			if _, duplicate := s.seen[msg.Name]; duplicate {
				continue
			}
			if _, duplicate := seen[msg.Name]; duplicate {
				continue
			}
			seen[msg.Name] = msg.CreateTime
			if msg.CreateTime.After(cursor) {
				cursor = msg.CreateTime
			}
			if msg.Sender.Name != "" && msg.Sender.Name != self {
				incoming = append(incoming, Notification{AccountID: accountID, Space: space, Message: msg.Name, Created: msg.CreateTime})
			}
		}
		if batch.Next == "" {
			break
		}
		if pages[batch.Next] {
			return nil, ErrNetwork
		}
		page = batch.Next
		pages[page] = true
	}
	for name, created := range s.seen {
		if created.After(cursor.Add(-notificationOverlap)) {
			seen[name] = created
		}
	}
	s.cursor, s.checked, s.seen = cursor, time.Now(), seen
	return incoming, nil
}
