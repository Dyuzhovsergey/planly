// Package reminders computes and delivers server-side calendar reminders.
package reminders

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/Dyuzhovsergey/planly/internal/birthday"
	"github.com/Dyuzhovsergey/planly/internal/event"
	"github.com/Dyuzhovsergey/planly/internal/recurrence"
)

const lateWindow = 15 * time.Minute

type EventList interface {
	List(context.Context, string, string, event.ListInput) ([]event.Event, error)
}

type BirthdayList interface {
	Occurrences(context.Context, string, birthday.RangeInput) ([]birthday.Occurrence, error)
}

type OccurrenceList interface {
	List(context.Context, string, recurrence.Kind, string, string, string) ([]recurrence.Occurrence, error)
}

type LeadTimes interface {
	LeadTimes(context.Context, string) ([]int, error)
}

type Planner struct {
	Events      EventList
	Birthdays   BirthdayList
	Occurrences OccurrenceList
	Leads       LeadTimes
}

// Notice carries a stable delivery key and an expiry to avoid stale notifications.
type Notice struct {
	Key, Title, Body, Date string
	ExpiresAt              time.Time
}

// Due reads live data on each pass. An edit or deletion replaces the previous
// schedule without leaving behind a second queue of old calendar objects.
func (p Planner) Due(ctx context.Context, owner, zone string, now time.Time) ([]Notice, error) {
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return nil, err
	}
	var notices []Notice
	var failures error
	localNow := now.In(loc)
	from := localNow.AddDate(0, 0, 4).Format(time.DateOnly)
	to := localNow.AddDate(0, 0, 6).Format(time.DateOnly)
	birthdays, err := p.Birthdays.Occurrences(ctx, owner, birthday.RangeInput{From: from, To: to})
	if err != nil {
		failures = errors.Join(failures, fmt.Errorf("birthday reminders: %w", err))
	}
	for _, item := range birthdays {
		date, err := dateAtNine(item.Date, loc)
		if err != nil {
			failures = errors.Join(failures, err)
			continue
		}
		due := date.AddDate(0, 0, -5)
		if notice, ok := dueNotice(now, due, date, "birthday:"+item.BirthdayID+":"+item.Date, "День рождения через 5 дней", item.Name, item.Date); ok {
			notices = append(notices, notice)
		}
	}

	leads, err := p.Leads.LeadTimes(ctx, owner)
	if err != nil {
		return notices, errors.Join(failures, err)
	}
	for _, minutes := range leads {
		if minutes <= 0 || !event.ValidReminderMinutes(minutes) {
			continue
		}
		lead := time.Duration(minutes) * time.Minute
		from := now.Add(lead - lateWindow).In(loc).Format(time.DateOnly)
		to := now.Add(lead).In(loc).AddDate(0, 0, 1).Format(time.DateOnly)
		events, err := p.Events.List(ctx, owner, zone, event.ListInput{From: from, To: to})
		if err != nil {
			failures = errors.Join(failures, fmt.Errorf("event reminders: %w", err))
		}
		for _, item := range events {
			if item.ReminderMinutes != minutes {
				continue
			}
			start, _, timed := item.Schedule.Times()
			if !timed {
				day, _, _ := item.Schedule.Dates()
				start, err = dateAtNine(day.String(), loc)
				if err != nil {
					failures = errors.Join(failures, err)
					continue
				}
			}
			if notice, ok := dueNotice(now, start.Add(-lead), start, "event:"+item.ID, "Напоминание о мероприятии", item.Title, start.In(loc).Format(time.DateOnly)); ok {
				notices = append(notices, notice)
			}
		}
		repeats, err := p.Occurrences.List(ctx, owner, recurrence.Event, zone, from, to)
		if err != nil {
			failures = errors.Join(failures, fmt.Errorf("recurring event reminders: %w", err))
		}
		for _, item := range repeats {
			if item.ReminderMinutes != minutes {
				continue
			}
			var start time.Time
			if item.Schedule.Type == "timed" {
				start, err = time.Parse(time.RFC3339Nano, item.Schedule.Start)
			} else {
				start, err = dateAtNine(item.Schedule.StartDate, loc)
			}
			if err != nil {
				failures = errors.Join(failures, err)
				continue
			}
			id := "series:" + item.SeriesID + ":" + item.Date
			if notice, ok := dueNotice(now, start.Add(-lead), start, id, "Напоминание о мероприятии", item.Title, start.In(loc).Format(time.DateOnly)); ok {
				notices = append(notices, notice)
			}
		}
	}
	return notices, failures
}

func dateAtNine(value string, loc *time.Location) (time.Time, error) {
	date, err := time.Parse(time.DateOnly, value)
	if err != nil {
		return time.Time{}, err
	}
	return time.Date(date.Year(), date.Month(), date.Day(), 9, 0, 0, 0, loc), nil
}

func dueNotice(now, due, start time.Time, id, title, body, date string) (Notice, bool) {
	expires := due.Add(lateWindow)
	if start.Before(expires) {
		expires = start
	}
	if due.After(now) || !now.Before(expires) {
		return Notice{}, false
	}
	digest := sha256.Sum256([]byte(id + "|" + due.UTC().Format(time.RFC3339Nano)))
	return Notice{Key: hex.EncodeToString(digest[:]), Title: title, Body: body, Date: date, ExpiresAt: expires}, true
}
