package googlechat

import (
	"context"
	"net/http"
	"net/url"
	"regexp"
	"strings"
)

var sectionName = regexp.MustCompile(`^users/(me|[0-9]+)/sections/[A-Za-z0-9_.-]+$`)
var sectionItemName = regexp.MustCompile(`^users/(me|[0-9]+)/sections/[A-Za-z0-9_.-]+/items/[A-Za-z0-9_.-]+$`)

type Section struct {
	Name        string
	DisplayName string
	SectionType string
}

type SectionItem struct {
	Name  string
	Space string
}

func (s *Service) Sections(ctx context.Context, page string) (Page[Section], error) {
	var response struct {
		Sections      []Section
		NextPageToken string
	}
	err := s.get(ctx, "users/me/sections", page, url.Values{}, &response)
	return Page[Section]{Items: response.Sections, Next: response.NextPageToken}, err
}

func (s *Service) SectionItems(ctx context.Context, section, page string) (Page[SectionItem], error) {
	var response struct {
		SectionItems  []SectionItem
		NextPageToken string
	}
	if !sectionName.MatchString(section) {
		return Page[SectionItem]{}, ErrRejected
	}
	err := s.get(ctx, section+"/items", page, url.Values{}, &response)
	return Page[SectionItem]{Items: response.SectionItems, Next: response.NextPageToken}, err
}

func (s *Service) SaveSection(ctx context.Context, name, title string) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return ErrRejected
	}
	method, path := http.MethodPost, "users/me/sections"
	if name != "" {
		if !sectionName.MatchString(name) {
			return ErrRejected
		}
		method, path = http.MethodPatch, name+"?updateMask=displayName"
	}
	return s.write(ctx, scopeSections, method, path, map[string]string{"displayName": title}, nil)
}

func (s *Service) DeleteSection(ctx context.Context, name string) error {
	if !sectionName.MatchString(name) {
		return ErrRejected
	}
	return s.write(ctx, scopeSections, http.MethodDelete, name, nil, nil)
}

func (s *Service) PositionSection(ctx context.Context, name, position string) error {
	if !sectionName.MatchString(name) || (position != "START" && position != "END") {
		return ErrRejected
	}
	return s.write(ctx, scopeSections, http.MethodPost, name+":position", map[string]string{"relativePosition": position}, nil)
}

func (s *Service) MoveSectionItem(ctx context.Context, item, destination string) error {
	if !sectionItemName.MatchString(item) || !sectionName.MatchString(destination) {
		return ErrRejected
	}
	return s.write(ctx, scopeSections, http.MethodPost, item+":move", map[string]string{"targetSection": destination}, nil)
}

type Availability struct {
	State        string
	CustomStatus struct{ Text string }
}

func (s *Service) Availability(ctx context.Context) (Availability, error) {
	var availability Availability
	err := s.request(ctx, http.MethodGet, chatAPI+"users/me/availability", nil, &availability)
	return availability, err
}

func (s *Service) SetAvailability(ctx context.Context, state string) error {
	var action string
	switch state {
	case "ACTIVE":
		action = "markAsActive"
	case "AWAY":
		action = "markAsAway"
	case "DO_NOT_DISTURB":
		action = "markAsDoNotDisturb"
	default:
		return ErrRejected
	}
	payload := map[string]string{}
	if state == "DO_NOT_DISTURB" {
		payload["ttl"] = "3600s"
	}
	return s.write(ctx, scopeAvailability, http.MethodPost, "users/me/availability:"+action, payload, nil)
}

func (s *Service) SetCustomStatus(ctx context.Context, status string) error {
	var value any
	if status != "" {
		value = map[string]any{"text": status, "emoji": map[string]string{"unicode": "💬"}}
	}
	return s.write(ctx, scopeAvailability, http.MethodPatch, "users/me/availability?updateMask=customStatus", map[string]any{"customStatus": value}, nil)
}
