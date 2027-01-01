package delivery

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"github.com/jalaali/go-jalaali"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type providers struct {
	pool   *pgxpool.Pool
	sms    *Kavenegar
	fcm    *fcm
	tokens cipher.AEAD
}

func NewProviders(pool *pgxpool.Pool, sms *Kavenegar, serviceAccountJSON, deviceKey []byte) (Provider, error) {
	if pool == nil || sms == nil {
		return nil, errors.New("missing delivery dependency")
	}
	tokens, err := tokenCipher(deviceKey)
	if err != nil {
		return nil, err
	}
	push, err := newFCM(serviceAccountJSON)
	if err != nil {
		return nil, err
	}
	return &providers{pool, sms, push, tokens}, nil
}

func tokenCipher(key []byte) (cipher.AEAD, error) {
	if len(key) != 32 {
		return nil, errors.New("invalid device encryption key")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func tokenBinding(id string) ([]byte, error) {
	device, err := uuid.Parse(id)
	if err != nil {
		return nil, errors.New("invalid device identifier")
	}
	return []byte("device:" + device.String()), nil
}

// Bind the ciphertext to a single device, even if a database row is copied.
func SealToken(key []byte, deviceID, token string) ([]byte, error) {
	aead, err := tokenCipher(key)
	if err != nil {
		return nil, err
	}
	binding, err := tokenBinding(deviceID)
	if err != nil || strings.TrimSpace(token) == "" || len(token) > 4096 {
		return nil, errors.New("invalid device registration")
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err = rand.Read(nonce); err != nil {
		return nil, err
	}
	return aead.Seal(nonce, nonce, []byte(token), binding), nil
}

func (p *providers) openToken(id string, sealed []byte) (string, error) {
	binding, err := tokenBinding(id)
	n := p.tokens.NonceSize()
	if err != nil || len(sealed) < n {
		return "", errors.New("invalid device ciphertext")
	}
	raw, err := p.tokens.Open(nil, sealed[:n], sealed[n:], binding)
	return string(raw), err
}

func (p *providers) Send(ctx context.Context, m Message) Outcome {
	return p.dispatch(ctx, m).state
}

func (p *providers) dispatch(ctx context.Context, m Message) result {
	switch m.Channel {
	case "sms":
		var mobile string
		err := p.pool.QueryRow(ctx, "SELECT mobile FROM accounts WHERE id=$1", m.Recipient).Scan(&mobile)
		if err != nil {
			return beforeSend(err)
		}
		text := "وقتی لینک | " + m.Title
		if !m.Deadline.IsZero() {
			tehran, err := time.LoadLocation("Asia/Tehran")
			if err != nil {
				return result{state: Failed}
			}
			local := m.Deadline.In(tehran)
			y, month, day, err := jalaali.ToJalaali(local.Date())
			if err != nil {
				return result{state: Failed}
			}
			text += fmt.Sprintf("، مهلت پاسخ تا %04d/%02d/%02d ساعت %s به وقت تهران", y, month, day, local.Format("15:04"))
		}
		return p.sms.sms(ctx, mobile, text)
	case "push":
		var sealed []byte
		err := p.pool.QueryRow(ctx, `SELECT d.token_cipher FROM devices d JOIN sessions s ON s.id=d.session_id
   WHERE d.id=$1 AND d.token_ref=$2 AND s.actor=$3 AND s.revoked_at IS NULL
   AND s.expires>now() AND d.disabled_at IS NULL`, m.Target, m.fingerprint, m.Recipient).Scan(&sealed)
		if err != nil {
			return beforeSend(err)
		}
		device, err := p.openToken(m.Target, sealed)
		if err != nil {
			return result{state: Failed,code:"token_unavailable"}
		}
		return p.fcm.push(ctx, device, m)
	}
	return result{state: Failed}
}

func beforeSend(err error) result {
	if errors.Is(err, pgx.ErrNoRows) {
		return result{state: Skipped}
	}
	return result{state: Retryable}
}
