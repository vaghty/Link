package calendar

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/vaghty/Link/apps/api/internal/core"
)

var weekdays = []string{"sat", "sun", "mon", "tue", "wed", "thu", "fri"}

type hours struct {
	Day     string   `json:"day"`
	Windows []string `json:"windows"`
}
type schedule struct {
	Sid        int64   `json:"sid"`
	Version    int64   `json:"version"`
	Weekly     []hours `json:"weekly"`
	Exceptions []hours `json:"exceptions"`
}

func minuteText(m int) string { return fmt.Sprintf("%02d:%02d", m/60, m%60) }

func getSchedule(ctx context.Context, c *core.Call) (any, error) {
	bid := c.Num("bid")
	data := schedule{Weekly: []hours{}, Exceptions: []hours{}}
	err := c.Tx.QueryRow(ctx, `SELECT id,schedule_version FROM specialists WHERE bid=$1 AND actor=$2 AND active FOR SHARE`, bid, c.Actor).Scan(&data.Sid, &data.Version)
	if err != nil {
		return nil, resolve(err)
	}
	rows, err := c.Tx.Query(ctx, `SELECT weekday, lower(local_minutes),upper(local_minutes) FROM hours
         WHERE bid=$1 AND sid=$2 ORDER BY weekday,local_minutes`, bid, data.Sid)
	if err != nil {
		return nil, err
	}
	var byDay [7][]string
	var day, from, to int
	_, err = pgx.ForEachRow(rows, []any{&day, &from, &to}, func() error {
		byDay[day] = append(byDay[day], minuteText(from)+"-"+minuteText(to))
		return nil
	})
	if err != nil {
		return nil, err
	}
	for i, v := range byDay {
		if len(v) > 0 {
			data.Weekly = append(data.Weekly, hours{weekdays[i], v})
		}
	}
	rows, err = c.Tx.Query(ctx, `SELECT to_char(local_day,'YYYY-MM-DD'),windows FROM exceptions
         WHERE bid=$1 AND sid=$2 ORDER BY local_day`, bid, data.Sid)
	if err != nil {
		return nil, err
	}
	data.Exceptions, err = pgx.CollectRows(rows, pgx.RowToStructByPos[hours])
	return data, err
}

type workPlan map[string][]window

func (data schedule) plan() (workPlan, error) {
	result := workPlan{}
	for n, set := range [][]hours{data.Weekly, data.Exceptions} {
		for _, entry := range set {
			if _, dup := result[entry.Day]; dup {
				return nil, core.Invalid()
			}
			if n == 0 {
				if !slices.Contains(weekdays, entry.Day) {
					return nil, core.Invalid()
				}
			} else if _, err := time.Parse(time.DateOnly, entry.Day); err != nil {
				return nil, core.Invalid()
			}
			result[entry.Day] = []window{}
			for _, v := range entry.Windows {
				w, ok := parseWindow(v)
				if !ok {
					return nil, core.Invalid()
				}
				result[entry.Day] = append(result[entry.Day], w)
			}
			windows := result[entry.Day]
			slices.SortFunc(windows, func(a, b window) int { return a.From - b.From })
			for i := 1; i < len(windows); i++ {
				if windows[i].From < windows[i-1].To {
					return nil, core.Invalid()
				}
			}
			for i, w := range windows {
				entry.Windows[i] = minuteText(w.From) + "-" + minuteText(w.To)
			}
		}
	}
	return result, nil
}

func (plan workPlan) fits(span period) bool {
	local := span.Start.In(tehran)
	list, ok := plan[local.Format(time.DateOnly)]
	if !ok {
		list = plan[weekdays[(int(local.Weekday())+1)%7]]
	}
	return within(list, span.Start, int(span.End.Sub(span.Start)/time.Minute), time.Time{})
}

func (plan workPlan) check(ctx context.Context, c *core.Call, bid, sid int64) error {
	rows, err := c.Tx.Query(ctx, `SELECT lower(span),upper(span) FROM slots
        WHERE bid=$1 AND sid=$2 AND upper(span)>$3 AND (kind='booked' OR (kind='hold' AND expires>$3))
        ORDER BY lower(span)`, bid, sid, c.Now())
	if err != nil {
		return err
	}
	var conflicts []string
	var p period
	_, err = pgx.ForEachRow(rows, []any{&p.Start, &p.End}, func() error {
		if !plan.fits(p) {
			conflicts = append(conflicts, p.Start.In(tehran).Format("2006-01-02 15:04"))
		}
		return nil
	})
	if err != nil {
		return err
	}
	if len(conflicts) != 0 {
		return core.Fail(409, "SCHEDULE_CONFLICT", "زمان‌های ناسازگار با برنامهٔ تازه‌ "+strings.Join(conflicts, "، "))
	}
	return nil
}

func putSchedule(ctx context.Context, c *core.Call) (any, error) {
	var data schedule
	if json.Unmarshal(c.Body, &data) != nil || data.Weekly == nil || data.Exceptions == nil {
		return nil, core.Invalid()
	}
	plan, err := data.plan()
	if err != nil {
		return nil, err
	}
	bid := c.Num("bid")
	d, err := loadDiary(ctx, c, calendarKey{bid, data.Sid}, true)
	if err != nil {
		return nil, err
	}
	if d.owner != c.Actor || d.specialist != c.Actor || !d.active {
		return nil, core.Denied()
	}
	if data.Version != c.Version {
		return nil, core.Stale()
	}
	tag, err := c.Tx.Exec(ctx, `UPDATE specialists SET schedule_version=schedule_version+1
        WHERE bid=$1 AND id=$2 AND schedule_version=$3`, bid, data.Sid, data.Version)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, core.Stale()
	}
	if err := plan.check(ctx, c, bid, data.Sid); err != nil {
		return nil, err
	}
	if _, err := c.Tx.Exec(ctx, `DELETE FROM hours WHERE bid=$1 AND sid=$2`, bid, data.Sid); err != nil {
		return nil, err
	}
	if _, err := c.Tx.Exec(ctx, `DELETE FROM exceptions WHERE bid=$1 AND sid=$2`, bid, data.Sid); err != nil {
		return nil, err
	}
	for index, key := range weekdays {
		for _, w := range plan[key] {
			if _, err := c.Tx.Exec(ctx, `INSERT INTO hours(bid,sid,weekday,local_minutes) VALUES($1,$2,$3,int4range($4,$5))`,
				bid, data.Sid, index, w.From, w.To); err != nil {
				return nil, err
			}
		}
	}
	for _, e := range data.Exceptions {
		if _, err := c.Tx.Exec(ctx, `INSERT INTO exceptions(bid,sid,local_day,windows) VALUES($1,$2,$3,$4)`, bid, data.Sid, e.Day, e.Windows); err != nil {
			return nil, err
		}
	}
	data.Version++
	return data, c.Audit(ctx, entity("schedule", data.Sid), map[string]any{"version": data.Version})
}
