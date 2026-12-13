package tui

import (
	"context"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/dcaceresc/buzon/backend/googlechat"
)

func (m *GoogleChat) addOrganizationCommands(add addChatCommand) {
	if m.service.CanManageSections() {
		add("google_chat.sections", "", "sections secciones", m.sectionsMenu)
	}
	if m.service.CanManageAvailability() {
		add("google_chat.availability", "", "status estado", m.availabilityMenu)
	}
	add("google_chat.search_filters", "", "filters filtros", m.searchFiltersMenu)
	add("google_chat.mentions", "", "mentions menciones", func() tea.Cmd {
		cmd := m.openMessageSearch()
		m.search.mentions = true
		m.search.options = googlechat.SearchOptions{}
		return tea.Batch(cmd, m.fetchMessageSearch(m.search, "", ""))
	})
}

func collectChatPages[T any](load func(string) (googlechat.Page[T], error)) ([]T, error) {
	var items []T
	seen := map[string]bool{}
	for page := ""; !seen[page]; {
		seen[page] = true
		result, err := load(page)
		if err != nil {
			return nil, err
		}
		items = append(items, result.Items...)
		page = result.Next
		if page == "" {
			break
		}
	}
	return items, nil
}

func (m *GoogleChat) sectionsMenu() tea.Cmd {
	return m.chatAction(func(ctx context.Context, s *googlechat.Service) (func() tea.Cmd, error) {
		sections, err := collectChatPages(func(page string) (googlechat.Page[googlechat.Section], error) { return s.Sections(ctx, page) })
		return func() tea.Cmd {
			var menu []PaletteCommand
			m.choices(&menu, t("google_chat.new_section"), func() tea.Cmd { return m.editSection(googlechat.Section{}) })
			for _, section := range sections {
				label := sectionLabel(section)
				m.choices(&menu, label, func() tea.Cmd { return m.sectionMenu(section, sections) })
			}
			return m.actionMenu(menu)
		}, err
	})
}

func sectionLabel(section googlechat.Section) string {
	if label := chatText(section.DisplayName, false); label != "" {
		return label
	}
	if section.SectionType == "DIRECT_MESSAGES" {
		return t("google_chat.new_chat")
	}
	return t("google_chat.sections")
}

func (m *GoogleChat) editSection(section googlechat.Section) tea.Cmd {
	return m.promptAction(t("google_chat.section_name"), "", section.DisplayName, func(name string) tea.Cmd {
		return m.chatAction(func(ctx context.Context, s *googlechat.Service) (func() tea.Cmd, error) {
			return nil, s.SaveSection(ctx, section.Name, name)
		})
	})
}

func (m *GoogleChat) sectionMenu(section googlechat.Section, sections []googlechat.Section) tea.Cmd {
	return m.chatAction(func(ctx context.Context, s *googlechat.Service) (func() tea.Cmd, error) {
		items, err := collectChatPages(func(page string) (googlechat.Page[googlechat.SectionItem], error) {
			return s.SectionItems(ctx, section.Name, page)
		})
		return func() tea.Cmd {
			var menu []PaletteCommand
			if section.SectionType == "CUSTOM_SECTION" {
				m.choices(&menu, t("google_chat.rename_section"), func() tea.Cmd { return m.editSection(section) })
				m.choices(&menu, t("google_chat.delete_section"), func() tea.Cmd {
					return m.confirmAction(t("google_chat.delete_section")+" · "+sectionLabel(section), func() tea.Cmd {
						return m.chatAction(func(ctx context.Context, s *googlechat.Service) (func() tea.Cmd, error) {
							return nil, s.DeleteSection(ctx, section.Name)
						})
					})
				})
				for _, position := range []struct{ value, label string }{{"START", "section_first"}, {"END", "section_last"}} {
					m.choices(&menu, t("google_chat."+position.label), func() tea.Cmd {
						return m.chatAction(func(ctx context.Context, s *googlechat.Service) (func() tea.Cmd, error) {
							return nil, s.PositionSection(ctx, section.Name, position.value)
						})
					})
				}
			}
			for _, item := range items {
				for _, space := range m.spaces.Items {
					if item.Space != space.Name {
						continue
					}
					m.choices(&menu, m.spaceLabel(space), func() tea.Cmd { return m.sectionItemMenu(item, space, section, sections) })
					break
				}
			}
			return m.actionMenu(menu)
		}, err
	})
}

func (m *GoogleChat) sectionItemMenu(item googlechat.SectionItem, space googlechat.Space, source googlechat.Section, sections []googlechat.Section) tea.Cmd {
	var menu []PaletteCommand
	m.choices(&menu, t("google_chat.open"), func() tea.Cmd {
		m.clearFilter()
		m.unreadOnly = false
		m.restoreSpaceSelection(space.Name)
		return m.openSpace()
	})
	for _, destination := range sections {
		if source.Name == destination.Name {
			continue
		}
		m.choices(&menu, t("google_chat.move_section")+" · "+sectionLabel(destination), func() tea.Cmd {
			return m.chatAction(func(ctx context.Context, s *googlechat.Service) (func() tea.Cmd, error) {
				return nil, s.MoveSectionItem(ctx, item.Name, destination.Name)
			})
		})
	}
	return m.actionMenu(menu)
}

func (m *GoogleChat) availabilityMenu() tea.Cmd {
	return m.chatAction(func(ctx context.Context, s *googlechat.Service) (func() tea.Cmd, error) {
		current, err := s.Availability(ctx)
		return func() tea.Cmd {
			var menu []PaletteCommand
			for _, state := range []struct{ value, label string }{{"ACTIVE", "active"}, {"AWAY", "away"}, {"DO_NOT_DISTURB", "do_not_disturb"}} {
				label := t("google_chat." + state.label)
				if strings.EqualFold(current.State, state.value) {
					label = "✓ " + label
				}
				m.choices(&menu, label, func() tea.Cmd {
					return m.chatAction(func(ctx context.Context, s *googlechat.Service) (func() tea.Cmd, error) {
						return nil, s.SetAvailability(ctx, state.value)
					})
				})
			}
			m.choices(&menu, t("google_chat.custom_status"), func() tea.Cmd {
				return m.promptAction(t("google_chat.custom_status"), "", current.CustomStatus.Text, func(value string) tea.Cmd {
					return m.chatAction(func(ctx context.Context, s *googlechat.Service) (func() tea.Cmd, error) {
						return nil, s.SetCustomStatus(ctx, value)
					})
				})
			})
			m.choices(&menu, t("google_chat.clear_status"), func() tea.Cmd {
				return m.chatAction(func(ctx context.Context, s *googlechat.Service) (func() tea.Cmd, error) {
					return nil, s.SetCustomStatus(ctx, "")
				})
			})
			return m.actionMenu(menu)
		}, err
	})
}

func (m *GoogleChat) searchFiltersMenu() tea.Cmd {
	var menu []PaletteCommand
	m.choices(&menu, t("google_chat.filter_sender"), func() tea.Cmd {
		return m.promptAction(t("google_chat.filter_sender"), "name@example.org", m.searchOptions.Sender, func(value string) tea.Cmd {
			if !strings.Contains(value, "@") || strings.ContainsAny(value, " /\\t") {
				m.actionStatus = t("google_chat.action_rejected")
				return nil
			}
			m.searchOptions.Sender = value
			return m.openMessageSearch()
		})
	})
	for _, filter := range []struct {
		key   string
		value *time.Time
	}{{"filter_after", &m.searchOptions.After}, {"filter_before", &m.searchOptions.Before}} {
		m.choices(&menu, t("google_chat."+filter.key), func() tea.Cmd {
			return m.promptAction(t("google_chat."+filter.key), "YYYY-MM-DD", "", func(value string) tea.Cmd {
				date, err := time.ParseInLocation(time.DateOnly, value, time.Local)
				if err != nil {
					m.actionStatus = t("google_chat.action_rejected")
					return nil
				}
				*filter.value = date
				return m.openMessageSearch()
			})
		})
	}
	m.choices(&menu, t("google_chat.filter_attachments"), func() tea.Cmd {
		m.searchOptions.HasAttachment = !m.searchOptions.HasAttachment
		return m.openMessageSearch()
	})
	m.choices(&menu, t("google_chat.filter_reset"), func() tea.Cmd {
		m.searchOptions = googlechat.SearchOptions{}
		return m.openMessageSearch()
	})
	return m.actionMenu(menu)
}
