// Package core defines the unit of work passed to each operation.
package core

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/vaghty/Link/apps/api/internal/telemetry"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type Handler func(context.Context, *Call) (any, error)
type Call struct {
	Tx                                                                          pgx.Tx
	Actor, Version                                                              int64
	Offset                                                                      int
	Op, Reason, Session, AdminSession, Intent, Browser, IP, Origin, Permissions string
	Body                                                                        json.RawMessage
	Params                                                                      map[string]string
	Now                                                                         func() time.Time
	ID                                                                          func() string
	RealProviders                                                               bool
	CommitFailure                                                               bool
}

func (c *Call) Num(k string) int64 { n, _ := strconv.ParseInt(c.Params[k], 10, 64); return n }

type Problem struct {
	Status               int
	Code, Message, Field string
}

func (p *Problem) Error() string { return p.Code }
func Fail(status int, code, message string) error {
	return &Problem{Status: status, Code: code, Message: message}
}
func Invalid() error {
	return Fail(422, "FIELD_INVALID", "اطلاعات واردشده را بررسی کن.")
}
func Stale() error {
	return Fail(412, "VERSION_CHANGED", "اطلاعات تغییر کرده است. نسخه تازه را بررسی کن.")
}
func Denied() error  { return Fail(403, "FORBIDDEN", "اجازه این کار را نداری.") }
func Missing() error { return Fail(404, "NOT_FOUND", "این مورد در دسترس نیست.") }

func (c *Call) Audit(ctx context.Context, target string, delta any) error {
	_, err := c.Tx.Exec(ctx, "insert into audit(actor,target,action,delta,at) values(nullif($1::bigint,0),$2,$3,$4,$5)", c.Actor, target, c.Op, map[string]any{"change": delta, "reason": c.Reason}, c.Now())
	return err
}
func (c *Call) Emit(ctx context.Context, topic, entity string, recipient int64, payload any) error {
	const insert = "insert into outbox(id,topic,entity,recipient,payload,due,traceparent) values($1,$2,$3,nullif($4::bigint,0),$5,$6,$7)"
	now := c.Now()
	if _, err := c.Tx.Exec(ctx, insert, c.ID(), topic, entity, recipient, payload, now, telemetry.TraceParent(ctx)); err != nil {
		return err
	}
	// Snapshot the version so moving or cancelling can invalidate a queued reminder.
	if topic != "booking.confirmed" && topic != "booking.moved" {
		return nil
	}
	id, err := strconv.ParseInt(strings.TrimPrefix(entity, "booking:"), 10, 64)
	if err != nil {
		return fmt.Errorf("booking entity: %w", err)
	}
	_, err = c.Tx.Exec(ctx, `insert into outbox(id,topic,entity,recipient,payload,due)
 select $1,'booking.reminder',$2,b.customer,jsonb_build_object('version',b.version),lower(s.span)-interval '2 hours'
 from bookings b join slots s on (s.bid,s.sid,s.id)=(b.bid,b.sid,b.slot)
 where b.id=$3 and b.customer=$4 and lower(s.span)>$5::timestamptz+interval '2 hours'`, c.ID(), entity, id, recipient, now)
	return err
}
