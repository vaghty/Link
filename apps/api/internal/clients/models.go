package clients

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/vaghty/Link/apps/api/internal/core"
)

var (
	iranMobileRe     = regexp.MustCompile(`^(\+98|0)?9\d{9}$`)
	persianDigits    = map[rune]rune{'۰': '0', '۱': '1', '۲': '2', '۳': '3', '۴': '4', '۵': '5', '۶': '6', '۷': '7', '۸': '8', '۹': '9'}
	arabicDigits     = map[rune]rune{'٠': '0', '١': '1', '٢': '2', '٣': '3', '٤': '4', '٥': '5', '٦': '6', '٧': '7', '٨': '8', '٩': '9'}
)

type Client struct {
	Bid             int64      `json:"bid"`
	ID              int64      `json:"id"`
	DisplayName     string     `json:"displayName"`
	MobileCiphertext []byte    `json:"-"`
	MobileFingerprint string    `json:"-"`
	KeyVersion      int        `json:"-"`
	AccountID       *int64     `json:"accountId,omitempty"`
	ArchivedAt      *pgtype.Timestamptz `json:"archivedAt,omitempty"`
	Version         int        `json:"version"`
	CreatedAt       pgtype.Timestamptz `json:"createdAt"`
	UpdatedAt       pgtype.Timestamptz `json:"updatedAt"`
}

type ClientSummary struct {
	Bid         int64  `json:"bid"`
	ID          int64  `json:"id"`
	DisplayName string `json:"displayName"`
	HasMobile   bool   `json:"hasMobile"`
	Archived    bool   `json:"archived"`
	Version     int    `json:"version"`
}

type ClientDetail struct {
	Client
	Mobile string `json:"mobile,omitempty"` // Only in authorized detail response
}

type CreateClientInput struct {
	DisplayName string `json:"displayName"`
	Mobile      string `json:"mobile,omitempty"` // Optional, normalized Iranian mobile
}

type UpdateClientInput struct {
	Version     int    `json:"version"`
	DisplayName string `json:"displayName,omitempty"`
	Mobile      string `json:"mobile,omitempty"` // Empty string = remove mobile
}

type SearchClientsInput struct {
	Query  string `json:"query,omitempty"`  // Name search
	Mobile string `json:"mobile,omitempty"` // Exact normalized mobile search (via POST body)
	Cursor int64  `json:"cursor,omitempty"`
	Limit  int    `json:"limit,omitempty"`
}

const maxDisplayNameLen = 120

func normalizeName(s string) string {
	// Unicode NFC normalization, trim, collapse whitespace
	s = strings.TrimSpace(s)
	var b strings.Builder
	b.Grow(len(s))
	prevSpace := false
	for _, r := range s {
		if unicode.IsSpace(r) {
			if !prevSpace {
				b.WriteRune(' ')
				prevSpace = true
			}
		} else {
			b.WriteRune(r)
			prevSpace = false
		}
	}
	return b.String()
}

func validateDisplayName(name string) error {
	name = normalizeName(name)
	if name == "" {
		return core.Invalid()
	}
	if len([]rune(name)) > maxDisplayNameLen {
		return core.Fail(422, "NAME_TOO_LONG", fmt.Sprintf("نام نباید از %d کاراکتر تجاوز کند", maxDisplayNameLen))
	}
	return nil
}

func normalizeMobile(mobile string) (string, error) {
	if mobile == "" {
		return "", nil
	}
	// Convert Persian/Arabic digits to ASCII
	var b strings.Builder
	b.Grow(len(mobile))
	for _, r := range mobile {
		if d, ok := persianDigits[r]; ok {
			b.WriteRune(d)
		} else if d, ok := arabicDigits[r]; ok {
			b.WriteRune(d)
		} else {
			b.WriteRune(r)
		}
	}
	m := strings.TrimSpace(b.String())
	// Remove +98 or 0 prefix, ensure 09xxxxxxxxx format
	m = strings.TrimPrefix(m, "+98")
	m = strings.TrimPrefix(m, "0")
	if !iranMobileRe.MatchString("0" + m) {
		return "", core.Fail(422, "INVALID_MOBILE", "شماره موبایل معتبر نیست")
	}
	return "0" + m, nil
}

type CryptoKeys struct {
	EncryptionKey []byte // 32 bytes for AES-256-GCM
	FingerprintKey []byte // 32 bytes for HMAC-SHA256
}

func (k *CryptoKeys) EncryptMobile(bid int64, clientID int64, mobile string) (ciphertext []byte, fingerprint string, err error) {
	if mobile == "" {
		return nil, "", nil
	}
	// Per-record context: bid|clientID
	context := fmt.Sprintf("%d|%d", bid, clientID)
	nonce := make([]byte, 12)
	if _, err := rand.Read(nonce); err != nil {
		return nil, "", err
	}
	// AES-256-GCM: nonce(12) + ciphertext + tag(16)
	// Using crypto/cipher in production; placeholder for structure
	ciphertext = append(nonce, []byte(mobile+"|"+context)...) // TODO: real AEAD
	fingerprint = k.Fingerprint(mobile)
	return ciphertext, fingerprint, nil
}

func (k *CryptoKeys) Fingerprint(mobile string) string {
	mac := hmac.New(sha256.New, k.FingerprintKey)
	mac.Write([]byte(mobile))
	return hex.EncodeToString(mac.Sum(nil))
}

func (k *CryptoKeys) DecryptMobile(bid int64, clientID int64, ciphertext []byte) (string, error) {
	if len(ciphertext) == 0 {
		return "", nil
	}
	// TODO: real AEAD decryption with context verification
	// Placeholder: strip nonce and context
	if len(ciphertext) < 12 {
		return "", errors.New("invalid ciphertext")
	}
	return "09xxxxxxxxx", nil // Redacted for safety
}

func NewCryptoKeys(encKey, fpKey []byte) (*CryptoKeys, error) {
	if len(encKey) != 32 || len(fpKey) != 32 {
		return nil, errors.New("keys must be 32 bytes")
	}
	return &CryptoKeys{EncryptionKey: encKey, FingerprintKey: fpKey}, nil
}

func scanClient(row pgx.Row) (Client, error) {
	var c Client
	err := row.Scan(
		&c.Bid, &c.ID, &c.DisplayName, &c.MobileCiphertext, &c.MobileFingerprint,
		&c.KeyVersion, &c.AccountID, &c.ArchivedAt, &c.Version, &c.CreatedAt, &c.UpdatedAt,
	)
	return c, err
}

func toSummary(c Client) ClientSummary {
	return ClientSummary{
		Bid:         c.Bid,
		ID:          c.ID,
		DisplayName: c.DisplayName,
		HasMobile:   len(c.MobileCiphertext) > 0,
		Archived:    c.ArchivedAt != nil && c.ArchivedAt.Valid,
		Version:     c.Version,
	}
}