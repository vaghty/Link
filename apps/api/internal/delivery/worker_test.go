package delivery

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/vaghty/Link/apps/api/internal/core"
	"github.com/vaghty/Link/apps/api/internal/testdb"
)

type simulated func(context.Context, Message) Outcome

func (s simulated) Send(ctx context.Context, m Message) Outcome { return s(ctx, m) }

type fixture struct {
	Worker
	ctx context.Context
	now time.Time
}

func setup(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{ctx: context.Background(), now: time.Date(2027, 1, 3, 8, 0, 0, 0, time.UTC)}
	f.Worker = Worker{Pool: testdb.New(t), Now: func() time.Time { return f.now }, Provider: Synthetic{}}
	f.exec(t, "UPDATE outbox SET done_at=$1", f.now)
	return f
}

func (f *fixture) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := f.Pool.Exec(f.ctx, sql, args...); err != nil {
		t.Fatal(err)
	}
}

func (f *fixture) emit(t *testing.T, topic, entity string, recipient int64) string {
	t.Helper()
	id := uuid.NewString()
	f.exec(t, `INSERT INTO outbox(id,topic,entity,recipient,due,payload) VALUES($1,$2,$3,$4,$5,'{"version":1,"role":"customer"}')`, id, topic, entity, recipient, f.now)
	return id
}
func (f *fixture) run(t *testing.T, expected bool) {
	t.Helper()
	busy, err := f.RunOnce(f.ctx)
	if err != nil || busy != expected {
		t.Fatalf("worker busy=%v err=%v", busy, err)
	}
}
func (f *fixture) assert(t *testing.T, id, channel, want string, wantTries int) {
	t.Helper()
	var state string
	var tries int
	err := f.Pool.QueryRow(f.ctx, `SELECT state,tries FROM deliveries WHERE event=$1 AND channel=$2`, id, channel).Scan(&state, &tries)
	if want == "" && errors.Is(err, pgx.ErrNoRows) {
		return
	}
	if err != nil || tries != wantTries || state != want {
		t.Fatalf("%s state=%s tries=%d err=%v", channel, state, tries, err)
	}
}
func (f *fixture) reason(t *testing.T, id, channel, want string) {
	t.Helper()
	var reason string
	err := f.Pool.QueryRow(f.ctx, "SELECT failure_code FROM deliveries WHERE event=$1 AND channel=$2", id, channel).Scan(&reason)
	if err != nil || reason != want {
		t.Fatalf("reason=%s err=%v", reason, err)
	}
}
func (f *fixture) call(op string, user int64, id string) (any, error) {
	var out any
	err := pgx.BeginFunc(f.ctx, f.Pool, func(tx pgx.Tx) error {
		var err error
		out, err = Handlers()[op](f.ctx, &core.Call{Tx: tx, Now: f.Now, Actor: user, Params: map[string]string{"event": id}})
		return err
	})
	return out, err
}

func TestT13InboxSurvivesSMSFailureAndNoPush(t *testing.T) {
	f := setup(t)
	id := f.emit(t, "booking.confirmed", "booking:1", 2)
	f.Provider = simulated(func(_ context.Context, m Message) Outcome {
		if m.Channel != "sms" || m.Path != "/appointments/1" || m.Recipient != 2 || m.Event != id {
			t.Fatalf("bad destination: %+v", m)
		}
		return Retryable
	})
	f.run(t, true)
	f.assert(t, id, "inbox", "delivered", 1)
	f.assert(t, id, "sms", "retryable", 1)
	f.assert(t, id, "push", "", 0)
	f.run(t, false)
	f.now = f.now.Add(time.Minute)
	f.run(t, true)
	f.now = f.now.Add(5 * time.Minute)
	f.run(t, true)
	f.assert(t, id, "sms", "failed", 3)
	f.reason(t, id, "sms", "retry_exhausted")
	f.run(t, false)
	if _, err := f.call("post_notifications_event_seen", 3, id); err == nil {
		t.Fatal("cross-account read accepted")
	}
	if _, err := f.call("post_notifications_event_seen", 2, id); err != nil {
		t.Fatal(err)
	}
	response, err := f.call("get_notifications", 2, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range response.([]notification) {
		if n.Event == id && n.Seen && n.Target == "/appointments/1" {
			return
		}
	}
	t.Fatal("notification not readable")
}

func TestT25LeaseRecoveryAndDeviceLogout(t *testing.T) {
	f := setup(t)
	session := uuid.NewString()
	f.exec(t, "INSERT INTO sessions(id,actor,expires) VALUES($1,2,$2)", session, f.now.Add(time.Hour))
	f.exec(t, "INSERT INTO devices(id,session_id,token_ref) VALUES(gen_random_uuid(),$1,'synthetic')", session)
	id := f.emit(t, "booking.confirmed", "booking:1", 2)
	e, err := f.claim(f.ctx)
	if err != nil {
		t.Fatal(err)
	}
	dests, err := f.prepare(f.ctx, e)
	if err != nil || len(dests) != 2 {
		t.Fatalf("%v: %v", dests, err)
	}
	f.exec(t, "UPDATE sessions SET revoked_at=$1 WHERE id=$2", f.now, session)
	f.exec(t, "UPDATE deliveries SET state='sending',tries=1 WHERE event=$1 AND channel='sms'", id)
	f.Provider = simulated(func(_ context.Context, m Message) Outcome {
		t.Errorf("unexpected resend: %s", m.Channel)
		return Failed
	})
	f.run(t, false)
	f.now = f.now.Add(31 * time.Second)
	var wg sync.WaitGroup
	for range 6 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := f.RunOnce(f.ctx); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	f.assert(t, id, "inbox", "delivered", 1)
	f.assert(t, id, "sms", "unknown", 1)
	f.assert(t, id, "push", "skipped", 0)
	f.reason(t, id, "push", "stale")
	f.reason(t, id, "sms", "transport_unknown")
	f.run(t, false)
}

func TestRemindersRecheckVersionAndRenewal(t *testing.T) {
	f := setup(t)
	id := f.emit(t, "booking.reminder", "booking:1", 2)
	f.exec(t, "UPDATE bookings SET version=version+1 WHERE id=1")
	f.run(t, true)
	f.assert(t, id, "inbox", "", 0)
	previous := "order:00000000-0000-4000-8000-000000000001"
	grace := f.emit(t, "subscription.grace", previous, 1)
	f.run(t, true)
	f.assert(t, grace, "inbox", "", 0)
	f.now = time.Date(2027, 1, 14, 0, 0, 0, 0, time.UTC)
	grace = f.emit(t, "subscription.grace", previous, 1)
	f.run(t, true)
	f.assert(t, grace, "inbox", "delivered", 1)
}

func TestUnknownTargetsNeverLeaveOrigin(t *testing.T) {
	for _, entity := range []string{"https://mock.invalid", "booking:../", "proposal:0", "order://mock.invalid", "order:1", "unknown:2"} {
		if destination(entity, "specialist") != "/notifications" {
			t.Errorf("unsafe destination %s", entity)
		}
	}
}
