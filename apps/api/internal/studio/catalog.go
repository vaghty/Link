package studio

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/vaghty/Link/apps/api/internal/core"
)

const serviceSQL = `select jsonb_strip_nulls(jsonb_build_object('service',v.id,'bid',v.bid,'sid',o.sid,'title',v.title,'description',v.details,'image',v.image,'active',v.active,'rial',o.rial,'minutes',o.minutes,'version',o.version))
from services v join offerings o on o.bid=v.bid and o.service=v.id
join businesses b on b.id=v.bid join specialists s on (s.bid,s.id,s.actor)=(o.bid,o.sid,b.owner_id) `

func services(ctx context.Context, c *core.Call) (any, error) {
	return list(ctx, c, serviceSQL+`where ($1::bigint=0 or v.bid=$1) and v.title ilike '%'||$2||'%' and ($3='' or $3=case when v.active then 'active' else 'inactive' end)
 order by v.id desc,v.bid limit 51 offset $4`, c.Num("bid"), c.Params["q"], c.Params["status"], c.Offset)
}
func saveService(ctx context.Context, c *core.Call) (any, error) {
	var q struct {
		Title, Description, Image string
		Minutes                   int
		Rial                      int64
		Active                    bool
	}
	if json.Unmarshal(c.Body, &q) != nil || q.Minutes > 1440 || q.Rial > 9_007_199_254_740_990 {
		return nil, core.Invalid()
	}
	bid, id := c.Num("bid"), c.Num("service")
	var sid int64
	// Same lock order as reserve. A confirmation will see either the old or new snapshot.
	err := c.Tx.QueryRow(ctx, `select s.id from businesses b join specialists s on s.bid=b.id and s.actor=b.owner_id and s.active where b.id=$1 for share of b`, bid).Scan(&sid)
	if err != nil {
		return nil, err
	}
	if _, err = c.Tx.Exec(ctx, "select id from specialists where id=$1 for update", sid); err != nil {
		return nil, err
	}
	if err = validImage(ctx, c, q.Image, "service"); err != nil {
		return nil, err
	}
	if id == 0 {
		err = c.Tx.QueryRow(ctx, `insert into services(bid,title,details,active,image) values($1,$2,nullif($3,''),$4,nullif($5,'')::uuid) returning id`, bid, q.Title, q.Description, q.Active, q.Image).Scan(&id)
		if err != nil {
			return nil, err
		}
		_, err = c.Tx.Exec(ctx, "insert into offerings(bid,sid,service,minutes,rial) values($1,$2,$3,$4,$5)", bid, sid, id, q.Minutes, q.Rial)
	} else {
		tag, e := c.Tx.Exec(ctx, `update offerings set minutes=$1,rial=$2,version=version+1 where (bid,sid,service,version)=($3,$4,$5,$6)`, q.Minutes, q.Rial, bid, sid, id, c.Version)
		if e != nil {
			return nil, e
		}
		if tag.RowsAffected() == 0 {
			return nil, core.Stale()
		}
		_, err = c.Tx.Exec(ctx, `update services set title=$1,details=nullif($2,''),active=$3,image=nullif($4,'')::uuid where bid=$5 and id=$6`, q.Title, q.Description, q.Active, q.Image, bid, id)
	}
	if err != nil {
		return nil, err
	}
	if err = c.Audit(ctx, fmt.Sprintf("service:%d:%d", bid, id), object{"minutes": q.Minutes, "rial": q.Rial, "active": q.Active}); err != nil {
		return nil, err
	}
	return one(ctx, c, serviceSQL+" where v.bid=$1 and v.id=$2", bid, id)
}

const postSQL = `select jsonb_strip_nulls(jsonb_build_object('post',id,'image',image,'visible',visible,'caption',caption,'version',version)) from posts `

func posts(ctx context.Context, c *core.Call) (any, error) {
	return list(ctx, c, postSQL+"where bid=$1 and not deleted order by id desc limit 51 offset $2", c.Num("bid"), c.Offset)
}
func savePost(ctx context.Context, c *core.Call) (any, error) {
	bid, id := c.Num("bid"), c.Num("post")
	if c.Op == "delete_owner_bid_posts_post" {
		tag, err := c.Tx.Exec(ctx, "update posts set visible=false,deleted=true,version=version+1 where bid=$1 and id=$2 and not deleted", bid, id)
		if err != nil {
			return nil, err
		}
		if tag.RowsAffected() == 0 {
			return nil, core.Missing()
		}
		return object{"state": "deleted"}, c.Audit(ctx, target(c, "post"), object{"deleted": true})
	}
	var q struct {
		Image, Caption string
		Visible        bool
	}
	if json.Unmarshal(c.Body, &q) != nil {
		return nil, core.Invalid()
	}
	if err := validImage(ctx, c, q.Image, "post"); err != nil {
		return nil, err
	}
	if id == 0 {
		if err := c.Tx.QueryRow(ctx, `insert into posts(bid,image,caption,visible) values($1,$2,nullif($3,''),$4) returning id`, bid, q.Image, q.Caption, q.Visible).Scan(&id); err != nil {
			return nil, err
		}
	} else {
		tag, err := c.Tx.Exec(ctx, `update posts set image=$1,caption=nullif($2,''),visible=$3,version=version+1 where bid=$4 and id=$5 and version=$6 and not deleted`, q.Image, q.Caption, q.Visible, bid, id, c.Version)
		if err != nil {
			return nil, err
		}
		if tag.RowsAffected() == 0 {
			return nil, core.Stale()
		}
	}
	if err := c.Audit(ctx, fmt.Sprintf("post:%d:%d", bid, id), object{"visible": q.Visible}); err != nil {
		return nil, err
	}
	return one(ctx, c, postSQL+"where bid=$1 and id=$2", bid, id)
}
