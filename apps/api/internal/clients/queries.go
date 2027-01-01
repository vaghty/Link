package clients

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/vaghty/Link/apps/api/internal/core"
)

type ClientStore struct {
	keys *CryptoKeys
}

func NewClientStore(keys *CryptoKeys) *ClientStore {
	return &ClientStore{keys: keys}
}

func (s *ClientStore) Create(ctx context.Context, c *core.Call, bid, specialist int64, input CreateClientInput) (Client, error) {
	if err := validateDisplayName(input.DisplayName); err != nil {
		return Client{}, err
	}
	mobile, err := normalizeMobile(input.Mobile)
	if err != nil {
		return Client{}, err
	}

	// Check for duplicate fingerprint within tenant
	if mobile != "" {
		fp := s.keys.Fingerprint(mobile)
		var exists bool
		err := c.Tx.QueryRow(ctx, `SELECT true FROM clients WHERE bid=$1 AND mobile_fingerprint=$2`, bid, fp).Scan(&exists)
		if err == nil {
			return Client{}, core.Fail(409, "DUPLICATE_MOBILE", "این شماره موبایل قبلاً در این کسب‌وکار ثبت شده است")
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return Client{}, err
		}
	}

	// Check for duplicate account_id within tenant
	if input.Mobile != "" {
		// We'll link account_id during online booking association, not here
	}

	displayName := normalizeName(input.DisplayName)
	var ciphertext []byte
	var fingerprint string
	if mobile != "" {
		// Need client ID first - use RETURNING to get it, then update with encryption
		// For simplicity, encrypt with placeholder ID 0, then update after insert
		ciphertext, fingerprint, err = s.keys.EncryptMobile(bid, 0, mobile)
		if err != nil {
			return Client{}, err
		}
	}

	var client Client
	err = c.Tx.QueryRow(ctx, `
		INSERT INTO clients(bid, display_name, mobile_ciphertext, mobile_fingerprint, key_version, created_by)
		VALUES($1, $2, $3, $4, 1, $5)
		RETURNING bid, id, display_name, mobile_ciphertext, mobile_fingerprint, key_version, account_id, archived_at, version, created_at, updated_at`,
		bid, displayName, ciphertext, fingerprint, specialist).Scan(
		&client.Bid, &client.ID, &client.DisplayName, &client.MobileCiphertext, &client.MobileFingerprint,
		&client.KeyVersion, &client.AccountID, &client.ArchivedAt, &client.Version, &client.CreatedAt, &client.UpdatedAt,
	)
	if err != nil {
		return Client{}, err
	}

	// Re-encrypt with actual client ID if mobile provided
	if mobile != "" {
		ciphertext, fingerprint, err = s.keys.EncryptMobile(bid, client.ID, mobile)
		if err != nil {
			return Client{}, err
		}
		_, err = c.Tx.Exec(ctx, `UPDATE clients SET mobile_ciphertext=$1, mobile_fingerprint=$2 WHERE bid=$3 AND id=$4`,
			ciphertext, fingerprint, bid, client.ID)
		if err != nil {
			return Client{}, err
		}
		client.MobileCiphertext = ciphertext
		client.MobileFingerprint = fingerprint
	}

	return client, nil
}

func (s *ClientStore) Get(ctx context.Context, c *core.Call, bid, id int64) (Client, error) {
	var client Client
	err := c.Tx.QueryRow(ctx, `
		SELECT bid, id, display_name, mobile_ciphertext, mobile_fingerprint, key_version, account_id, archived_at, version, created_at, updated_at
		FROM clients WHERE bid=$1 AND id=$2`, bid, id).Scan(
		&client.Bid, &client.ID, &client.DisplayName, &client.MobileCiphertext, &client.MobileFingerprint,
		&client.KeyVersion, &client.AccountID, &client.ArchivedAt, &client.Version, &client.CreatedAt, &client.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Client{}, core.Missing()
		}
		return Client{}, err
	}
	return client, nil
}

func (s *ClientStore) GetDetail(ctx context.Context, c *core.Call, bid, id int64) (ClientDetail, error) {
	client, err := s.Get(ctx, c, bid, id)
	if err != nil {
		return ClientDetail{}, err
	}
	var detail ClientDetail
	detail.Client = client
	if len(client.MobileCiphertext) > 0 {
		mobile, err := s.keys.DecryptMobile(bid, id, client.MobileCiphertext)
		if err != nil {
			return ClientDetail{}, err
		}
		detail.Mobile = mobile
	}
	return detail, nil
}

func (s *ClientStore) List(ctx context.Context, c *core.Call, bid int64, cursor int64, limit int, query string) ([]ClientSummary, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	sql := `SELECT bid, id, display_name, mobile_ciphertext, mobile_fingerprint, key_version, account_id, archived_at, version, created_at, updated_at
		FROM clients WHERE bid=$1`
	args := []any{bid}
	if query != "" {
		sql += ` AND display_name ILIKE $2`
		args = append(args, "%"+query+"%")
	}
	sql += ` AND archived_at IS NULL ORDER BY updated_at DESC, id DESC LIMIT $` + fmt.Sprintf("%d", len(args)+1)
	args = append(args, limit+1) // +1 to detect hasMore
	if cursor > 0 {
		sql = strings.Replace(sql, "LIMIT", "AND id < $"+fmt.Sprintf("%d", len(args))+" LIMIT", 1)
		args = append(args, cursor)
	}
	rows, err := c.Tx.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	clients, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Client, error) { return scanClient(r) })
	if err != nil {
		return nil, err
	}
	summaries := make([]ClientSummary, 0, len(clients))
	for _, c := range clients {
		if len(summaries) >= limit {
			break
		}
		summaries = append(summaries, toSummary(c))
	}
	return summaries, nil
}

func (s *ClientStore) SearchByMobile(ctx context.Context, c *core.Call, bid int64, mobile string) (ClientSummary, error) {
	mobile, err := normalizeMobile(mobile)
	if err != nil {
		return ClientSummary{}, err
	}
	if mobile == "" {
		return ClientSummary{}, core.Invalid()
	}
	fp := s.keys.Fingerprint(mobile)
	var client Client
	err = c.Tx.QueryRow(ctx, `
		SELECT bid, id, display_name, mobile_ciphertext, mobile_fingerprint, key_version, account_id, archived_at, version, created_at, updated_at
		FROM clients WHERE bid=$1 AND mobile_fingerprint=$2`, bid, fp).Scan(
		&client.Bid, &client.ID, &client.DisplayName, &client.MobileCiphertext, &client.MobileFingerprint,
		&client.KeyVersion, &client.AccountID, &client.ArchivedAt, &client.Version, &client.CreatedAt, &client.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ClientSummary{}, core.Missing()
		}
		return ClientSummary{}, err
	}
	return toSummary(client), nil
}

func (s *ClientStore) Update(ctx context.Context, c *core.Call, bid, id int64, input UpdateClientInput) (Client, error) {
	var client Client
	err := c.Tx.QueryRow(ctx, `
		SELECT bid, id, display_name, mobile_ciphertext, mobile_fingerprint, key_version, account_id, archived_at, version, created_at, updated_at
		FROM clients WHERE bid=$1 AND id=$2 FOR UPDATE`, bid, id).Scan(
		&client.Bid, &client.ID, &client.DisplayName, &client.MobileCiphertext, &client.MobileFingerprint,
		&client.KeyVersion, &client.AccountID, &client.ArchivedAt, &client.Version, &client.CreatedAt, &client.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Client{}, core.Missing()
		}
		return Client{}, err
	}
	if client.Version != input.Version {
		return Client{}, core.Stale()
	}
	if client.ArchivedAt != nil && client.ArchivedAt.Valid {
		return Client{}, core.Fail(409, "ARCHIVED", "مخاطب بایگانی شده است. ابتدا بازیابی کنید")
	}

	displayName := client.DisplayName
	if input.DisplayName != "" {
		if err := validateDisplayName(input.DisplayName); err != nil {
			return Client{}, err
		}
		displayName = normalizeName(input.DisplayName)
	}

	mobile := ""
	hasMobileChange := false
	if input.Mobile != "" || (input.Mobile == "" && len(client.MobileCiphertext) > 0) {
		hasMobileChange = true
		mobile, _ = normalizeMobile(input.Mobile) // Empty string = remove
	}

	if hasMobileChange {
		// Remove old fingerprint
		if len(client.MobileCiphertext) > 0 {
			_, _ = c.Tx.Exec(ctx, `UPDATE clients SET mobile_ciphertext=NULL, mobile_fingerprint=NULL WHERE bid=$1 AND id=$2`, bid, id)
		}
		// Add new fingerprint if provided
		var ciphertext []byte
		var fingerprint string
		if mobile != "" {
			// Check duplicate
			fp := s.keys.Fingerprint(mobile)
			var exists bool
			err := c.Tx.QueryRow(ctx, `SELECT true FROM clients WHERE bid=$1 AND mobile_fingerprint=$2 AND id<>$3`, bid, fp, id).Scan(&exists)
			if err == nil {
				return Client{}, core.Fail(409, "DUPLICATE_MOBILE", "این شماره موبایل قبلاً در این کسب‌وکار ثبت شده است")
			}
			if !errors.Is(err, pgx.ErrNoRows) {
				return Client{}, err
			}
			ciphertext, fingerprint, err = s.keys.EncryptMobile(bid, id, mobile)
			if err != nil {
				return Client{}, err
			}
		}
		_, err = c.Tx.Exec(ctx, `UPDATE clients SET mobile_ciphertext=$1, mobile_fingerprint=$2 WHERE bid=$3 AND id=$4`,
			ciphertext, fingerprint, bid, id)
		if err != nil {
			return Client{}, err
		}
		client.MobileCiphertext = ciphertext
		client.MobileFingerprint = fingerprint
	}

	err = c.Tx.QueryRow(ctx, `
		UPDATE clients SET display_name=$1, version=version+1, updated_at=now()
		WHERE bid=$2 AND id=$3 RETURNING version, updated_at`, displayName, bid, id).Scan(&client.Version, &client.UpdatedAt)
	if err != nil {
		return Client{}, err
	}
	client.DisplayName = displayName
	return client, nil
}

func (s *ClientStore) Archive(ctx context.Context, c *core.Call, bid, id int64, version int) (Client, error) {
	var client Client
	err := c.Tx.QueryRow(ctx, `
		SELECT bid, id, display_name, mobile_ciphertext, mobile_fingerprint, key_version, account_id, archived_at, version, created_at, updated_at
		FROM clients WHERE bid=$1 AND id=$2 FOR UPDATE`, bid, id).Scan(
		&client.Bid, &client.ID, &client.DisplayName, &client.MobileCiphertext, &client.MobileFingerprint,
		&client.KeyVersion, &client.AccountID, &client.ArchivedAt, &client.Version, &client.CreatedAt, &client.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Client{}, core.Missing()
		}
		return Client{}, err
	}
	if client.Version != version {
		return Client{}, core.Stale()
	}
	if client.ArchivedAt != nil && client.ArchivedAt.Valid {
		return Client{}, core.Fail(409, "ALREADY_ARCHIVED", "مخاطب قبلاً بایگانی شده است")
	}
	_, err = c.Tx.Exec(ctx, `UPDATE clients SET archived_at=now(), version=version+1 WHERE bid=$1 AND id=$2`, bid, id)
	if err != nil {
		return Client{}, err
	}
	client.ArchivedAt = &pgtype.Timestamptz{Time: c.Now(), Valid: true}
	client.Version++
	return client, nil
}

func (s *ClientStore) Restore(ctx context.Context, c *core.Call, bid, id int64, version int) (Client, error) {
	var client Client
	err := c.Tx.QueryRow(ctx, `
		SELECT bid, id, display_name, mobile_ciphertext, mobile_fingerprint, key_version, account_id, archived_at, version, created_at, updated_at
		FROM clients WHERE bid=$1 AND id=$2 FOR UPDATE`, bid, id).Scan(
		&client.Bid, &client.ID, &client.DisplayName, &client.MobileCiphertext, &client.MobileFingerprint,
		&client.KeyVersion, &client.AccountID, &client.ArchivedAt, &client.Version, &client.CreatedAt, &client.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Client{}, core.Missing()
		}
		return Client{}, err
	}
	if client.Version != version {
		return Client{}, core.Stale()
	}
	if client.ArchivedAt == nil || !client.ArchivedAt.Valid {
		return Client{}, core.Fail(409, "NOT_ARCHIVED", "مخاطب بایگانی نشده است")
	}
	_, err = c.Tx.Exec(ctx, `UPDATE clients SET archived_at=NULL, version=version+1 WHERE bid=$1 AND id=$2`, bid, id)
	if err != nil {
		return Client{}, err
	}
	client.ArchivedAt = nil
	client.Version++
	return client, nil
}

func (s *ClientStore) FindOrCreateForBooking(ctx context.Context, c *core.Call, bid, specialist, accountID int64, mobile string) (int64, error) {
	// Called from booking confirmation for account-backed bookings
	// Upsert client linked to verified account
	mobile, err := normalizeMobile(mobile)
	if err != nil {
		return 0, err
	}
	fp := s.keys.Fingerprint(mobile)

	// Try existing by fingerprint
	var clientID int64
	err = c.Tx.QueryRow(ctx, `SELECT id FROM clients WHERE bid=$1 AND mobile_fingerprint=$2`, bid, fp).Scan(&clientID)
	if err == nil {
		// Link account_id if not set
		_, _ = c.Tx.Exec(ctx, `UPDATE clients SET account_id=$1, version=version+1 WHERE bid=$2 AND id=$3 AND account_id IS NULL`,
			accountID, bid, clientID)
		return clientID, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}

	// Try existing by account_id
	err = c.Tx.QueryRow(ctx, `SELECT id FROM clients WHERE bid=$1 AND account_id=$2`, bid, accountID).Scan(&clientID)
	if err == nil {
		// Update fingerprint if not set
		if mobile != "" {
			ciphertext, fingerprint, err := s.keys.EncryptMobile(bid, clientID, mobile)
			if err != nil {
				return 0, err
			}
			_, _ = c.Tx.Exec(ctx, `UPDATE clients SET mobile_ciphertext=$1, mobile_fingerprint=$2, version=version+1 WHERE bid=$3 AND id=$4`,
				ciphertext, fingerprint, bid, clientID)
		}
		return clientID, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}

	// Create new client linked to account
	displayName := "مشتری " + mobile // Placeholder; could fetch from account later
	ciphertext, fingerprint, err := s.keys.EncryptMobile(bid, 0, mobile)
	if err != nil {
		return 0, err
	}
	err = c.Tx.QueryRow(ctx, `
		INSERT INTO clients(bid, display_name, mobile_ciphertext, mobile_fingerprint, key_version, account_id, created_by)
		VALUES($1, $2, $3, $4, 1, $5, $6)
		RETURNING id`, bid, displayName, ciphertext, fingerprint, accountID, specialist).Scan(&clientID)
	if err != nil {
		return 0, err
	}
	// Re-encrypt with actual ID
	ciphertext, fingerprint, err = s.keys.EncryptMobile(bid, clientID, mobile)
	if err != nil {
		return 0, err
	}
	_, err = c.Tx.Exec(ctx, `UPDATE clients SET mobile_ciphertext=$1, mobile_fingerprint=$2 WHERE bid=$3 AND id=$4`,
		ciphertext, fingerprint, bid, clientID)
	return clientID, err
}