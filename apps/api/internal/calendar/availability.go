package calendar

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/vaghty/Link/apps/api/internal/core"
)

func (d diary) offering(ctx context.Context, c *core.Call, id int64, lock bool) (terms, error) {
	query := `SELECT s.title,o.minutes,o.rial,o.version FROM offerings o
        JOIN services s ON s.bid=o.bid AND s.id=o.service
        WHERE o.bid=$1 AND o.sid=$2 AND o.service=$3 AND s.active`
	if lock {
		query += " FOR SHARE OF o,s"
	}
	t := terms{Address: d.address}
	err := c.Tx.QueryRow(ctx, query, d.bid, d.sid, id).Scan(&t.Title, &t.Minutes, &t.Rial, &t.ServiceVersion)
	return t, resolve(err)
}

// Exception rows replace the weekly plan entirely, including [] for a holiday.
func (key calendarKey) workingHours(ctx context.Context, c *core.Call, start time.Time) ([]window, error) {
	local := start.In(tehran)
	var values []string
	err := c.Tx.QueryRow(ctx, `SELECT windows FROM exceptions WHERE bid=$1 AND sid=$2 AND local_day=$3`,
		key.bid, key.sid, local.Format(time.DateOnly)).Scan(&values)
	if err == nil {
		list := make([]window, 0, len(values))
		for _, v := range values {
			w, ok := parseWindow(v)
			if !ok {
				return nil, fmt.Errorf("invalid exception window for specialist %d", key.sid)
			}
			list = append(list, w)
		}
		return list, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	weekday := (int(local.Weekday()) + 1) % 7 // Saturday is day zero in the stored schedule.
	rows, err := c.Tx.Query(ctx, `SELECT lower(local_minutes),upper(local_minutes) FROM hours
        WHERE bid=$1 AND sid=$2 AND weekday=$3 ORDER BY local_minutes`, key.bid, key.sid, weekday)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[window])
}

func availability(ctx context.Context, c *core.Call) (any, error) {
	day, err := time.ParseInLocation(time.DateOnly, c.Params["day"], tehran)
	if err != nil {
		return nil, core.Invalid()
	}
	key, minutes, err := availableFor(ctx, c)
	if err != nil {
		return nil, err
	}
	if minutes <= 0 || minutes > 1440 {
		return nil, core.Invalid()
	}
	hours, err := key.workingHours(ctx, c, day)
	if err != nil {
		return nil, err
	}
	now := c.Now()
	rows, err := c.Tx.Query(ctx, `SELECT lower(span),upper(span) FROM slots 
        WHERE bid=$1 AND sid=$2 AND kind<>'released' AND (expires IS NULL OR expires>$3)
        AND span && tstzrange($4,$5,'[)')`, key.bid, key.sid, now, day, day.AddDate(0, 0, 1))
	if err != nil {
		return nil, err
	}
	busy, err := pgx.CollectRows(rows, pgx.RowToStructByPos[period])
	if err != nil {
		return nil, err
	}
	return suggestions(day, now, minutes, key.sid, hours, busy), nil
}

func availableFor(ctx context.Context, c *core.Call) (calendarKey, int, error) {
	var key calendarKey
	switch c.Op {
	case "get_bookings_booking_availability":
		s, b, err := existingBooking(ctx, c, false)
		if err != nil {
			return key, 0, err
		}
		if !s.active || b.State != "confirmed" || !b.Start.After(c.Now()) {
			return key, 0, conflict()
		}
		return s.calendarKey, b.snapshot.Minutes, nil
	case "get_owner_bid_availability":
		key.bid = c.Num("bid")
		err := c.Tx.QueryRow(ctx, `SELECT id FROM specialists WHERE bid=$1 AND actor=$2 AND active`, key.bid, c.Actor).Scan(&key.sid)
		if err != nil {
			return key, 0, resolve(err)
		}
		return key, int(c.Num("minutes")), nil
	default:
		key.sid = c.Num("sid")
		err := c.Tx.QueryRow(ctx, `SELECT id FROM businesses WHERE slug=$1`, c.Params["slug"]).Scan(&key.bid)
		if err != nil {
			return key, 0, resolve(err)
		}
		d, err := loadDiary(ctx, c, key, false)
		if err != nil {
			return key, 0, err
		}
		if !d.accepts(c.Now()) {
			return key, 0, core.Missing()
		}
		t, err := d.offering(ctx, c, c.Num("service"), false)
		return key, t.Minutes, err
	}
}

// GiST is the final check against concurrent holds, bookings and calendar blocks.
// A conflict must roll the entire operation back, including any superseded hold.
func (d diary) occupy(ctx context.Context, c *core.Call, start time.Time, minutes int, until *time.Time) (int64, error) {
	hours, err := d.workingHours(ctx, c, start)
	if err != nil {
		return 0, err
	}
	now := c.Now()
	if !within(hours, start, minutes, now) {
		return 0, occupied()
	}
	kind := "booked"
	if until != nil {
		if !until.After(now) {
			return 0, conflict()
		}
		kind = "hold"
	}
	var slotID int64
	err = c.Tx.QueryRow(ctx, `INSERT INTO slots (bid,sid,span,kind,expires)
        VALUES($1,$2,tstzrange($3,$4,'[)'),$5,$6) RETURNING id`,
		d.bid, d.sid, start, start.Add(time.Duration(minutes)*time.Minute), kind, until).Scan(&slotID)
	return slotID, err
}

func (key calendarKey) transitionSlot(ctx context.Context, c *core.Call, id int64, from, to string) error {
	tag, err := c.Tx.Exec(ctx, `UPDATE slots SET kind=$1,expires=NULL WHERE bid=$2 AND sid=$3 AND id=$4 AND kind=$5`, to, key.bid, key.sid, id, from)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return conflict()
	}
	return nil
}
