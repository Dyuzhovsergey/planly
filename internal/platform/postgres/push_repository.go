package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/Dyuzhovsergey/planly/internal/reminders"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PushRepository binds registrations to valid sessions and tracks deliveries.
type PushRepository struct{ pool *pgxpool.Pool }

func NewPushRepository(pool *pgxpool.Pool) *PushRepository { return &PushRepository{pool: pool} }

func (r *PushRepository) Register(ctx context.Context, session []byte, token string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var hash []byte
	if err := tx.QueryRow(ctx, `SELECT token_hash FROM sessions
		WHERE token_hash=$1 AND expires_at > now() FOR UPDATE`, session).Scan(&hash); err != nil {
		return fmt.Errorf("lock push session: %w", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM push_devices WHERE session_hash=$1 AND token<>$2`, session, token); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO push_devices(token,session_hash) VALUES ($1,$2)
		ON CONFLICT (token) DO UPDATE SET session_hash=EXCLUDED.session_hash`, token, session); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *PushRepository) Unregister(ctx context.Context, session []byte) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM push_devices WHERE session_hash=$1`, session)
	return err
}

func (r *PushRepository) Devices(ctx context.Context) ([]reminders.Device, error) {
	rows, err := r.pool.Query(ctx, `SELECT d.token, u.id::text, u.time_zone, s.token_hash
		FROM push_devices d JOIN sessions s ON s.token_hash=d.session_hash
		JOIN users u ON u.id=s.user_id WHERE s.expires_at > now()`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []reminders.Device
	for rows.Next() {
		var d reminders.Device
		if err := rows.Scan(&d.Token, &d.Owner, &d.TimeZone, &d.SessionHash); err != nil {
			return nil, err
		}
		result = append(result, d)
	}
	return result, rows.Err()
}

func (r *PushRepository) LeadTimes(ctx context.Context, owner string) ([]int, error) {
	rows, err := r.pool.Query(ctx, `SELECT minutes FROM (
		SELECT reminder_minutes AS minutes FROM events WHERE user_id=$1 AND reminder_minutes>0
		UNION SELECT (definition->>'reminderMinutes')::integer FROM recurrence_series
			WHERE user_id=$1 AND kind='event' AND definition ? 'reminderMinutes'
		UNION SELECT (e.state->'overrides'->>'reminderMinutes')::integer
			FROM recurrence_exceptions e JOIN recurrence_series s ON s.id=e.series_id
			WHERE s.user_id=$1 AND s.kind='event' AND e.state->'overrides' ? 'reminderMinutes'
	) AS active_leads WHERE minutes>0`, owner)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []int
	for rows.Next() {
		var minutes int
		if err := rows.Scan(&minutes); err != nil {
			return nil, err
		}
		result = append(result, minutes)
	}
	return result, rows.Err()
}

func (r *PushRepository) Claim(ctx context.Context, d reminders.Device, n reminders.Notice, now time.Time) (bool, error) {
	tag, err := r.pool.Exec(ctx, `INSERT INTO push_deliveries(token,delivery_key,claimed_until)
		SELECT d.token,$3,$4 FROM push_devices d JOIN sessions s ON s.token_hash=d.session_hash
			WHERE d.token=$1 AND d.session_hash=$2 AND s.expires_at>now() FOR KEY SHARE OF d,s
		ON CONFLICT (token,delivery_key) DO UPDATE SET claimed_until=EXCLUDED.claimed_until
			WHERE NOT push_deliveries.sent AND push_deliveries.claimed_until <= $5`,
		d.Token, d.SessionHash, n.Key, now.Add(time.Minute), now)
	return err == nil && tag.RowsAffected() == 1, err
}

func (r *PushRepository) Complete(ctx context.Context, d reminders.Device, n reminders.Notice) error {
	_, err := r.pool.Exec(ctx, `UPDATE push_deliveries SET sent=true WHERE token=$1 AND delivery_key=$2`, d.Token, n.Key)
	return err
}

func (r *PushRepository) Remove(ctx context.Context, d reminders.Device) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM push_devices WHERE token=$1 AND session_hash=$2`, d.Token, d.SessionHash)
	return err
}

func (r *PushRepository) Prune(ctx context.Context, before time.Time) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM push_deliveries WHERE claimed_until<$1`, before)
	return err
}
