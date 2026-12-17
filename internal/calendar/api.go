// Package calendar wraps the Google Calendar v3 API.
package calendar

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"time"

	"golang.org/x/oauth2"
	gcal "google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"
)

// Service wraps the Google Calendar API client.
type Service struct {
	svc *gcal.Service
}

// EventSummary is a simplified calendar event for display.
type EventSummary struct {
	ID          string `json:"id"`
	Summary     string `json:"summary"`
	Description string `json:"description,omitempty"`
	Start       string `json:"start"`
	End         string `json:"end"`
	Location    string `json:"location,omitempty"`
	ColorID     string `json:"colorId,omitempty"`
	HTMLLink    string `json:"html_link,omitempty"`
	Attendees   int    `json:"attendees,omitempty"`
	Creator     string `json:"creator,omitempty"`
}

// New creates a Service from an OAuth2 token source.
func New(ctx context.Context, ts oauth2.TokenSource) (*Service, error) {
	svc, err := gcal.NewService(ctx, option.WithTokenSource(ts))
	if err != nil {
		return nil, fmt.Errorf("create calendar service: %w", err)
	}
	return &Service{svc: svc}, nil
}

// ListEvents returns events in a time range.
func (s *Service) ListEvents(ctx context.Context, calendarID string, timeMin, timeMax time.Time, maxResults int64) ([]*EventSummary, error) {
	if calendarID == "" {
		calendarID = "primary"
	}
	if maxResults <= 0 {
		maxResults = 50
	}

	events, err := s.svc.Events.List(calendarID).
		TimeMin(timeMin.Format(time.RFC3339)).
		TimeMax(timeMax.Format(time.RFC3339)).
		MaxResults(maxResults).
		OrderBy("startTime").
		SingleEvents(true).
		Context(ctx).
		Do()
	if err != nil {
		return nil, fmt.Errorf("list events: %w", err)
	}

	result := make([]*EventSummary, 0, len(events.Items))
	for _, e := range events.Items {
		se := &EventSummary{
			ID:       e.Id,
			Summary:  e.Summary,
			ColorID:  e.ColorId,
			Start:    fmtDateTime(e.Start),
			End:      fmtDateTime(e.End),
			HTMLLink: e.HtmlLink,
		}
		if e.Description != "" {
			se.Description = truncate(e.Description, 200)
		}
		if e.Location != "" {
			se.Location = e.Location
		}
		if len(e.Attendees) > 0 {
			se.Attendees = len(e.Attendees)
		}
		if e.Creator != nil {
			se.Creator = e.Creator.Email
		}
		result = append(result, se)
	}
	return result, nil
}

// CreateEvent creates a new event. If withMeet is true, attaches a Google Meet link.
func (s *Service) CreateEvent(ctx context.Context, calendarID string, event *gcal.Event, withMeet bool) (*gcal.Event, error) {
	if calendarID == "" {
		calendarID = "primary"
	}
	call := s.svc.Events.Insert(calendarID, event)
	if withMeet {
		call.ConferenceDataVersion(1)
		event.ConferenceData = &gcal.ConferenceData{
			CreateRequest: &gcal.CreateConferenceRequest{
				RequestId: fmt.Sprintf("pi-google-%d", time.Now().UnixNano()),
				ConferenceSolutionKey: &gcal.ConferenceSolutionKey{
					Type: "hangoutsMeet",
				},
			},
		}
	}
	created, err := call.Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("create event: %w", err)
	}
	return created, nil
}

// GetEvent returns a single event by ID.
func (s *Service) GetEvent(ctx context.Context, calendarID, eventID string) (*gcal.Event, error) {
	if calendarID == "" {
		calendarID = "primary"
	}
	event, err := s.svc.Events.Get(calendarID, eventID).Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("get event: %w", err)
	}
	return event, nil
}

// UpdateEvent patches an existing event. Callers should start from the event
// returned by GetEvent: gcal.Event has no omitempty on scalar fields, so a
// freshly built Event would send "" for every unset field and wipe them.
func (s *Service) UpdateEvent(ctx context.Context, calendarID, eventID string, event *gcal.Event) (*gcal.Event, error) {
	if calendarID == "" {
		calendarID = "primary"
	}
	updated, err := s.svc.Events.Update(calendarID, eventID, event).Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("update event: %w", err)
	}
	return updated, nil
}

// DeleteEvent removes an event.
func (s *Service) DeleteEvent(ctx context.Context, calendarID, eventID string) error {
	if calendarID == "" {
		calendarID = "primary"
	}
	if err := s.svc.Events.Delete(calendarID, eventID).Context(ctx).Do(); err != nil {
		return fmt.Errorf("delete event: %w", err)
	}
	return nil
}

// SearchEvents queries events by text.
func (s *Service) SearchEvents(ctx context.Context, query string, maxResults int64) ([]*EventSummary, error) {
	if maxResults <= 0 {
		maxResults = 50
	}
	events, err := s.svc.Events.List("primary").
		Q(query).
		MaxResults(maxResults).
		OrderBy("startTime").
		SingleEvents(true).
		Context(ctx).
		Do()
	if err != nil {
		return nil, fmt.Errorf("search events: %w", err)
	}
	result := make([]*EventSummary, 0, len(events.Items))
	for _, e := range events.Items {
		result = append(result, &EventSummary{
			ID:      e.Id,
			Summary: e.Summary,
			ColorID: e.ColorId,
			Start:   fmtDateTime(e.Start),
			End:     fmtDateTime(e.End),
		})
	}
	return result, nil
}

// ListCalendars returns all calendars.
func (s *Service) ListCalendars(ctx context.Context) ([]*gcal.CalendarListEntry, error) {
	calList, err := s.svc.CalendarList.List().Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("list calendars: %w", err)
	}
	return calList.Items, nil
}

// GetFreeBusy checks availability.
func (s *Service) GetFreeBusy(ctx context.Context, calendarIDs []string, timeMin, timeMax time.Time) (map[string]gcal.FreeBusyCalendar, error) {
	if len(calendarIDs) == 0 {
		calendarIDs = []string{"primary"}
	}
	req := &gcal.FreeBusyRequest{
		TimeMin: timeMin.Format(time.RFC3339),
		TimeMax: timeMax.Format(time.RFC3339),
		Items:   make([]*gcal.FreeBusyRequestItem, len(calendarIDs)),
	}
	for i, id := range calendarIDs {
		req.Items[i] = &gcal.FreeBusyRequestItem{Id: id}
	}
	resp, err := s.svc.Freebusy.Query(req).Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("freebusy: %w", err)
	}
	return resp.Calendars, nil
}

// EventColor is one entry of the global event color palette.
type EventColor struct {
	ID         string
	Background string
	Foreground string
}

// ListEventColors returns the global event color palette, sorted by color ID.
func (s *Service) ListEventColors(ctx context.Context) ([]*EventColor, error) {
	colors, err := s.svc.Colors.Get().Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("list event colors: %w", err)
	}
	result := make([]*EventColor, 0, len(colors.Event))
	for id, c := range colors.Event {
		result = append(result, &EventColor{ID: id, Background: c.Background, Foreground: c.Foreground})
	}
	sort.Slice(result, func(i, j int) bool {
		a, aerr := strconv.Atoi(result[i].ID)
		b, berr := strconv.Atoi(result[j].ID)
		if aerr != nil || berr != nil {
			return result[i].ID < result[j].ID
		}
		return a < b
	})
	return result, nil
}

func fmtDateTime(dt *gcal.EventDateTime) string {
	if dt == nil {
		return ""
	}
	if dt.DateTime != "" {
		t, err := time.Parse(time.RFC3339, dt.DateTime)
		if err != nil {
			return dt.DateTime
		}
		return t.Format("Mon Jan 2 15:04 MST")
	}
	if dt.Date != "" {
		return dt.Date
	}
	return ""
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
