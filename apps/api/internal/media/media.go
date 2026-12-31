// Package media stages checked, metadata-free images before publication.
// Object keys stay server-side. Private downloads always require the original
// session and current access to the originating request.
package media

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/vaghty/Link/apps/api/internal/core"
)

const (
	maxBytes       = 5 << 20
	maxStored      = 8 << 20
	lifetime       = 10 * time.Minute
	signedLifetime = 2 * time.Minute
)

func Handlers() map[string]core.Handler {
	return map[string]core.Handler{
		"post_media":              begin,
		"post_media_media_finish": finish,
		"get_media_media":         resource,
	}
}

func fileURL(c *core.Call, id string) string {
	return strings.TrimSuffix(c.Origin, "/") + "/v1/files/" + id
}

func begin(ctx context.Context, c *core.Call) (any, error) {
	var q struct {
		Bid        int64
		Kind, Mime string
		Bytes      int64
	}
	if json.Unmarshal(c.Body, &q) != nil || q.Bytes < 1 || q.Bytes > maxBytes ||
		(q.Mime != "image/jpeg" && q.Mime != "image/png") {
		return nil, core.Invalid()
	}
	// Private images may only be staged for a current, public request form.
	// Uploading for an owner page never grants access to customer attachments.
	var permitted bool
	err := c.Tx.QueryRow(ctx, `SELECT CASE WHEN $2='private' THEN
        b.published AND NOT b.suspended AND b.calendar_open
        AND EXISTS(SELECT 1 FROM forms f,jsonb_array_elements(f.questions) q
            WHERE f.bid=b.id AND f.active AND q->>'kind'='photo')
        AND EXISTS(SELECT 1 FROM grants g WHERE g.bid=b.id AND g.starts<=$4 AND g.ends+interval '168 hours'>$4)
        ELSE b.owner_id=$3 END FROM businesses b WHERE b.id=$1`, q.Bid, q.Kind, c.Actor, c.Now()).Scan(&permitted)
	if err != nil {
		return nil, err
	}
	if !permitted {
		return nil, core.Missing()
	}
	id := c.ID()
	expires := c.Now().UTC().Add(lifetime)
	_, err = c.Tx.Exec(ctx, `INSERT INTO media(bid,id,uploader,kind,object_key) VALUES($1,$2,$3,$4,$5)`,
		q.Bid, id, c.Actor, q.Kind, "pending/"+id)
	if err != nil {
		return nil, err
	}
	_, err = c.Tx.Exec(ctx, `INSERT INTO blobs(media_id,mime,size,expires) VALUES($1,$2,$3,$4)`, id, q.Mime, q.Bytes, expires)
	if err != nil {
		return nil, err
	}
	return map[string]any{"media": id, "put": fileURL(c, id), "expires": expires}, nil
}

func finish(ctx context.Context, c *core.Call) (any, error) {
	id := c.Params["media"]
	tag, err := c.Tx.Exec(ctx, `UPDATE media m SET ready=true FROM blobs b
        WHERE m.id=$1 AND m.uploader=$2 AND b.media_id=m.id
        AND (m.ready OR b.expires>$3) AND (m.object_key LIKE 'minio/%' OR b.content IS NOT NULL)`, id, c.Actor, c.Now())
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, core.Fail(409, "UPLOAD_INCOMPLETE", "تصویر آماده نیست. بارگذاری را تکرار کن.")
	}
	return map[string]string{"state": "ok"}, nil
}

// Match only photo answers in the original form revision. A free-text answer
// resembling a UUID cannot authorize disclosure to the request recipient.
const access = `(m.uploader=session.actor OR (m.kind='private' AND EXISTS(
    SELECT 1 FROM requests r JOIN forms f ON f.bid=r.bid AND f.version=r.form_version
    JOIN specialists sp ON sp.bid=r.bid AND sp.id=r.sid
    CROSS JOIN LATERAL jsonb_array_elements(f.questions) q
    WHERE r.bid=m.bid AND r.customer=m.uploader AND sp.active AND sp.actor=session.actor
    AND q->>'kind'='photo' AND r.answers->>(q->>'key')=m.id::text)))`

func resource(ctx context.Context, c *core.Call) (any, error) {
	id := c.ID()
	expires := c.Now().UTC().Add(signedLifetime)
	tag, err := c.Tx.Exec(ctx, `INSERT INTO links(id,media_id,session_id,expires)
        SELECT $1,m.id,session.id,least(session.expires,$2) FROM media m JOIN sessions session ON session.id=$3
        WHERE m.id=$4 AND m.ready AND session.revoked_at IS NULL AND session.actor=$5 AND session.expires>$6 AND `+access,
		id, expires, c.Session, c.Params["media"], c.Actor, c.Now())
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, core.Missing()
	}
	return map[string]any{"url": fileURL(c, id), "expires": expires}, nil
}

type file struct {
	key, kind, mime string
	size            int
	content         []byte
}

func (f file) bucket() string {
	if f.kind == "private" {
		return "link-private"
	}
	return "link-public"
}

func (f file) objectKey(id string) string {
	return fmt.Sprintf("%s/%s", f.kind, id)
}
