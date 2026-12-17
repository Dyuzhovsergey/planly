package reminders

import (
	"context"
	"testing"
	"time"

	"github.com/Dyuzhovsergey/planly/internal/birthday"
	"github.com/Dyuzhovsergey/planly/internal/event"
	"github.com/Dyuzhovsergey/planly/internal/recurrence"
)

type calendarFixture struct {
	events []event.Event
	leads  []int
}

func (f *calendarFixture) List(_ context.Context, _ string, _ string, _ event.ListInput) ([]event.Event, error) {
	return f.events, nil
}

func (f *calendarFixture) LeadTimes(context.Context, string) ([]int, error) {
	return f.leads, nil
}

type birthdayFixture struct{ items []birthday.Occurrence }

func (f birthdayFixture) Occurrences(context.Context, string, birthday.RangeInput) ([]birthday.Occurrence, error) {
	return f.items, nil
}

type occurrenceFixture struct{ items []recurrence.Occurrence }

func (f occurrenceFixture) List(context.Context, string, recurrence.Kind, string, string, string) ([]recurrence.Occurrence, error) {
	return f.items, nil
}

func TestPlannerUsesCurrentScheduleAndSkipsExpiredReminders(t *testing.T) {
	now := time.Date(2026, 12, 11, 6, 0, 0, 0, time.UTC)
	schedule, err := event.NewTimedSchedule(now.Add(30*time.Minute), now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	source := &calendarFixture{
		events: []event.Event{{ID: "event", Title: "Meeting", Schedule: schedule, ReminderMinutes: 30}},
		leads:  []int{30},
	}
	p := Planner{
		Events: source, Leads: source,
		Birthdays: birthdayFixture{[]birthday.Occurrence{{BirthdayID: "person", Name: "Birthday", Date: "2026-12-16"}}},
		Occurrences: occurrenceFixture{[]recurrence.Occurrence{{
			SeriesID: "series", Date: "2026-12-11",
			Content: recurrence.Content{Title: "Repeat", ReminderMinutes: 30,
				Schedule: recurrence.Schedule{Type: "timed", Start: now.Add(30 * time.Minute).Format(time.RFC3339)}},
		}}},
	}
	items, err := p.Due(context.Background(), "owner", "Europe/Moscow", now)
	if err != nil || len(items) != 3 || items[0].Body != "Birthday" || items[1].Body != "Meeting" || items[2].Body != "Repeat" {
		t.Fatalf("initial reminders = %+v, %v", items, err)
	}
	if items[0].Date != "2026-12-16" || items[1].ExpiresAt != now.Add(15*time.Minute) {
		t.Fatalf("date/expiry = %+v", items)
	}
	moved, _ := event.NewTimedSchedule(now.Add(90*time.Minute), now.Add(2*time.Hour))
	source.events[0].Schedule = moved
	items, err = p.Due(context.Background(), "owner", "Europe/Moscow", now)
	if err != nil || len(items) != 2 || items[1].Body != "Repeat" {
		t.Fatalf("after move = %+v, %v", items, err)
	}
	source.events = nil
	items, err = p.Due(context.Background(), "owner", "Europe/Moscow", now.Add(time.Hour))
	if err != nil || len(items) != 0 {
		t.Fatalf("after deletion and expiry = %+v, %v", items, err)
	}
}

func TestBirthdaySubtractsCalendarDaysAcrossDST(t *testing.T) {
	now := time.Date(2027, 3, 25, 8, 0, 0, 0, time.UTC) // 09:00 CET before DST.
	source := &calendarFixture{}
	p := Planner{Events: source, Leads: source, Occurrences: occurrenceFixture{},
		Birthdays: birthdayFixture{[]birthday.Occurrence{{BirthdayID: "person", Date: "2027-03-30"}}},
	}
	items, err := p.Due(context.Background(), "owner", "Europe/Berlin", now)
	if err != nil || len(items) != 1 {
		t.Fatalf("DST birthday reminder = %+v, %v", items, err)
	}
}
