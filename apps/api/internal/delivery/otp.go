package delivery

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// OTP has no account or inbox destination before verification. Its durable
// attempt lives on the challenge, with the outbox lease fencing each update.
func (w Worker) dispatchOTP(ctx context.Context, e event) error {
	if w.OTP == nil || w.OpenOTP == nil {
		return errors.New("OTP delivery unavailable")
	}
	var mobile string
	var sealed []byte
	var tries int
	err := pgx.BeginFunc(ctx, w.Pool, func(tx pgx.Tx) error {
		now := w.Now()
		if err := e.active(ctx, tx, now); err != nil {
			return err
		}
		available, err := reserveSlot(ctx, tx, "sms")
		if err != nil {
			return err
		}
		if !available {
			return deferForQuota(ctx, tx, e, now)
		}
		err = tx.QueryRow(ctx, `UPDATE challenges SET otp_state='sending',otp_tries=otp_tries+1
   WHERE id=$1 AND otp_state IN ('queued','retryable') AND otp_tries<2
   AND NOT used AND expires>$2 AND sent_at IS NULL AND otp_ciphertext IS NOT NULL
   RETURNING mobile,otp_ciphertext,otp_tries`, e.entity, now).Scan(&mobile, &sealed, &tries)
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		// An abandoned send may already have reached the provider.
		_, err = tx.Exec(ctx, `UPDATE challenges SET otp_state=CASE WHEN otp_state='sending' THEN 'unknown' ELSE 'skipped' END,
   otp_ciphertext=NULL WHERE id=$1 AND otp_state IN ('queued','retryable','sending')`, e.entity)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "UPDATE outbox SET done_at=$2,lease_id=NULL,lease_until=NULL WHERE id=$1", e.id, now)
		return err
	})
	if err != nil || tries == 0 {
		return err
	}
	response := result{state: Failed}
	code, err := w.OpenOTP(e.entity, mobile, sealed)
	if err == nil {
		remote, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		response = w.OTP.otp(remote, mobile, code)
	}
	return pgx.BeginFunc(ctx, w.Pool, func(tx pgx.Tx) error {
		now := w.Now()
		if err := e.active(ctx, tx, now); err != nil {
			return err
		}
		retryAt := now.Add(max(time.Minute, response.delay))
		if response.state == Retryable && tries < 2 {
			tag, err := tx.Exec(ctx, `UPDATE challenges SET otp_state='retryable' WHERE id=$1 AND otp_state='sending'
    AND expires>$2 AND NOT used`, e.entity, retryAt)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 1 {
				_, err = tx.Exec(ctx, "UPDATE outbox SET due=$2,lease_id=NULL,lease_until=NULL WHERE id=$1", e.id, retryAt)
				return err
			}
		}
		if response.state == Retryable {
			response.state = Failed
		}
		_, err := tx.Exec(ctx, `UPDATE challenges SET otp_state=$2,otp_ciphertext=NULL,
   sent_at=CASE WHEN $2 IN ('accepted','delivered') AND expires>$3 AND NOT used THEN $3 END
   WHERE id=$1 AND otp_state='sending'`, e.entity, string(response.state), now)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "UPDATE outbox SET done_at=$2,lease_id=NULL,lease_until=NULL WHERE id=$1", e.id, now)
		return err
	})
}
