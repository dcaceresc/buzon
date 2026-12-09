package googlechat

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func (s *Service) SearchMessages(ctx context.Context, text, space, page string) (Page[Message], error) {
	text = strings.TrimSpace(text)
	if text == "" || space != "" && !spaceName.MatchString(space) {
		return Page[Message]{}, ErrRejected
	}
	filter := strconv.Quote(text)
	if space != "" {
		filter += " AND space.name = " + strconv.Quote(space)
	}
	body, err := json.Marshal(map[string]any{"filter": filter, "pageSize": 20, "pageToken": page})
	if err != nil {
		return Page[Message]{}, err
	}
	var response struct {
		Results       []struct{ Message Message }
		NextPageToken string
	}
	err = s.request(ctx, http.MethodPost, chatAPI+"spaces/-/messages:search", body, &response)
	result := Page[Message]{Next: response.NextPageToken}
	for _, entry := range response.Results {
		if MessageSpace(entry.Message.Name) != "" {
			result.Items = append(result.Items, entry.Message)
		}
	}
	return result, err
}

func MessageSpace(name string) string {
	space, _, ok := strings.Cut(name, "/messages/")
	if ok && validMessageName(space, name) {
		return space
	}
	return ""
}

func (s *Service) Space(ctx context.Context, name string) (Space, error) {
	var space Space
	if !spaceName.MatchString(name) {
		return space, ErrRejected
	}
	if err := s.request(ctx, http.MethodGet, chatAPI+name, nil, &space); err != nil {
		return space, err
	}
	spaces := []Space{space}
	s.identifyDirectMessages(ctx, spaces)
	return spaces[0], nil
}

func (s *Service) MessageContext(ctx context.Context, space, name string) (Page[Message], bool, bool, error) {
	latest, err := s.Messages(ctx, space, "")
	if err != nil {
		return latest, false, false, err
	}
	for _, msg := range latest.Items {
		if msg.Name == name {
			return latest, false, false, nil
		}
	}
	target, err := s.GetMessage(ctx, space, name)
	var response *ResponseError
	if errors.As(err, &response) && response.Status == http.StatusNotFound {
		return latest, false, true, nil
	}
	if err != nil {
		return latest, false, false, err
	}
	switch {
	case len(latest.Items) == 0, !target.CreateTime.Before(latest.Items[len(latest.Items)-1].CreateTime):
		latest.Items = append(latest.Items, target)
		return latest, false, false, nil
	}
	before, err := s.listMessages(ctx, space, "", url.Values{
		"filter":  {"createTime < " + strconv.Quote(target.CreateTime.Add(time.Nanosecond).UTC().Format(time.RFC3339Nano))},
		"orderBy": {"createTime desc"},
	})
	if err != nil {
		return latest, false, false, err
	}
	after, err := s.listMessages(ctx, space, "", url.Values{
		"filter":  {"createTime > " + strconv.Quote(target.CreateTime.UTC().Format(time.RFC3339Nano))},
		"orderBy": {"createTime asc"},
	})
	if err != nil {
		return latest, false, false, err
	}
	return Page[Message]{Items: append(append(before.Items, after.Items...), target)}, true, false, nil
}
