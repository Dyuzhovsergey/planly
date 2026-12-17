package reminders

import (
	"context"
	"errors"
	"log/slog"
	"time"
)

var ErrUnregistered = errors.New("push device no longer registered")

type Device struct {
	Token, Owner, TimeZone string
	SessionHash            []byte
}

type DeliveryStore interface {
	Devices(context.Context) ([]Device, error)
	Claim(context.Context, Device, Notice, time.Time) (bool, error)
	Complete(context.Context, Device, Notice) error
	Remove(context.Context, Device) error
	Prune(context.Context, time.Time) error
}

type Sender interface {
	Send(context.Context, Device, Notice) error
}

type Worker struct {
	Planner Planner
	Store   DeliveryStore
	Sender  Sender
}

func (w Worker) Run(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for ctx.Err() == nil {
		w.poll(ctx, time.Now())
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (w Worker) poll(ctx context.Context, now time.Time) {
	if err := w.Store.Prune(ctx, now.AddDate(0, 0, -7)); err != nil && ctx.Err() == nil {
		slog.Warn("push delivery history cleanup failed", "error", err)
	}
	devices, err := w.Store.Devices(ctx)
	if err != nil {
		if ctx.Err() == nil {
			slog.Warn("list push devices failed", "error", err)
		}
		return
	}
	byOwner := make(map[string][]Notice)
	for _, device := range devices {
		notices, seen := byOwner[device.Owner]
		if !seen {
			notices, err = w.Planner.Due(ctx, device.Owner, device.TimeZone, now)
			if err != nil && ctx.Err() == nil {
				slog.Warn("calculate push reminders failed", "error", err)
			}
			byOwner[device.Owner] = notices
		}
		for _, notice := range notices {
			current := time.Now()
			if ctx.Err() != nil || !current.Before(notice.ExpiresAt) {
				continue
			}
			if err := w.deliver(ctx, device, notice, current); err != nil && ctx.Err() == nil {
				slog.Warn("push reminder delivery failed", "error", err)
			}
		}
	}
}

func (w Worker) deliver(ctx context.Context, device Device, notice Notice, now time.Time) error {
	claimed, err := w.Store.Claim(ctx, device, notice, now)
	if err != nil || !claimed {
		return err
	}
	if err := w.Sender.Send(ctx, device, notice); errors.Is(err, ErrUnregistered) {
		return w.Store.Remove(ctx, device)
	} else if err != nil {
		return err
	}
	return w.Store.Complete(ctx, device, notice)
}
