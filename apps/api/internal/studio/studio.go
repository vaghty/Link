package studio

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/vaghty/Link/apps/api/internal/core"
	"strings"
)

func Handlers() map[string]core.Handler {
	return map[string]core.Handler{
		"post_otp": otp, "post_verify": verify, "delete_session": logout,
		"post_admin_login": disabledAdmin, "delete_admin_session": disabledAdmin,
		"put_devices_device": device, "delete_devices_device": device,
		"get_pages_slug": page, "get_owner_bid_preview": page,
		"get_pages_slug_posts": page, "get_pages_slug_reviews": page,
		"post_businesses": create, "get_owner_bid": business,
		"put_owner_bid_profile": edit, "put_owner_bid_publication": edit,
		"get_owner_bid_services": services, "post_owner_bid_services": saveService,
		"put_owner_bid_services_service": saveService,
		"get_owner_bid_posts":            posts, "post_owner_bid_posts": savePost,
		"put_owner_bid_posts_post": savePost, "delete_owner_bid_posts_post": savePost,
		"get_admin_businesses": businesses, "put_admin_businesses_bid": edit,
		"put_admin_businesses_bid_profile": edit, "get_admin_services": services,
		"put_admin_businesses_bid_services_service": saveService,
		"get_admin_reports":                         reports, "put_admin_reports_booking": moderate,
		"get_admin_rules": rules, "post_admin_rules": saveRule, "put_admin_rules_rule": saveRule,
		"post_admin_rules_test": testRule, "get_admin_audit": audit,
	}
}
func one(ctx context.Context, c *core.Call, q string, args ...any) (object, error) {
	var v object
	err := c.Tx.QueryRow(ctx, q, args...).Scan(&v)
	return v, err
}
func list(ctx context.Context, c *core.Call, q string, args ...any) ([]object, error) {
	rows, err := c.Tx.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[object])
}

const summary = `select jsonb_build_object('bid',b.id,'sid',s.id,'name',b.name,'slug',b.slug,'category',b.category,'version',b.version,'calendarOpen',b.calendar_open,'status',
 case when suspended then 'suspended' when not published then 'draft'
 when paid.ends>$1 then 'active' when paid.ends+interval '168 hours'>$1 then 'grace' else 'expired' end)
 from businesses b join specialists s on s.bid=b.id and s.actor=b.owner_id
 left join lateral(select max(ends) ends from grants where bid=b.id and starts<=$1)paid on true `

func business(ctx context.Context, c *core.Call) (any, error) {
	return one(ctx, c, summary+"where b.id=$2", c.Now(), c.Num("bid"))
}
func businesses(ctx context.Context, c *core.Call) (any, error) {
	return list(ctx, c, `select v || jsonb_strip_nulls(jsonb_build_object(
'futureBookings',(select count(*) from bookings k join slots t on (t.bid,t.sid,t.id)=(k.bid,k.sid,k.slot) where k.bid=z.id and k.state='confirmed' and lower(t.span)>$1),
'profile',jsonb_build_object('version',z.version,'address',z.address,'lat',z.lat,'lon',z.lon,'bio',z.bio,'avatar',z.avatar),
'end',g.ends,'graceEnd',g.ends+interval '168 hours')) from (`+summary+`where b.name ilike '%'||$2||'%' or b.slug ilike '%'||$2||'%') x(v)
 join businesses z on z.id=(v->>'bid')::bigint left join lateral(select max(ends) ends from grants where bid=z.id) g on true
 where $3='' or v->>'status'=$3 order by (v->>'bid')::bigint desc limit 51 offset $4`, c.Now(), c.Params["q"], c.Params["status"], c.Offset)
}
func create(ctx context.Context, c *core.Call) (any, error) {
	var q struct{ Name, Slug, Category string }
	if json.Unmarshal(c.Body, &q) != nil || len([]rune(q.Name)) > 100 {
		return nil, core.Invalid()
	}
	switch q.Category {
	case "barber", "salon", "tattoo":
	default:
		return nil, core.Invalid()
	}
	var id int64
	err := c.Tx.QueryRow(ctx, "insert into businesses(owner_id,name,slug,category) values($1,$2,$3,$4) returning id", c.Actor, q.Name, q.Slug, q.Category).Scan(&id)
	if err != nil {
		return nil, err
	}
	if _, err = c.Tx.Exec(ctx, "insert into specialists(bid,actor) values($1,$2)", id, c.Actor); err != nil {
		return nil, err
	}
	c.Params["bid"] = fmt.Sprint(id)
	if err = c.Audit(ctx, "business:"+c.Params["bid"], object{"version": 1}); err != nil {
		return nil, err
	}
	return business(ctx, c)
}
func profile(ctx context.Context, c *core.Call) (object, error) {
	return one(ctx, c, `select jsonb_strip_nulls(jsonb_build_object('address',address,'bio',bio,'lat',lat,'lon',lon,'avatar',avatar,'version',version)) from businesses where id=$1`, c.Num("bid"))
}
func validImage(ctx context.Context, c *core.Call, id, kind string) error {
	if id == "" {
		return nil
	}
	var ok bool
	err := c.Tx.QueryRow(ctx, `select true from media where bid=$1 and id=$2 and ready and kind=$3 for share`, c.Num("bid"), id, kind).Scan(&ok)
	if errors.Is(err, pgx.ErrNoRows) {
		return core.Invalid()
	}
	return err
}
func edit(ctx context.Context, c *core.Call) (any, error) {
	var q struct {
		Version                          int64
		Published, CalendarOpen, Enabled bool
		Address, Bio, Avatar             string
		Lat, Lon                         *float64
	}
	if json.Unmarshal(c.Body, &q) != nil {
		return nil, core.Invalid()
	}
	bid := c.Num("bid")
	var version int64
	if err := c.Tx.QueryRow(ctx, "select version from businesses where id=$1 for update", bid).Scan(&version); err != nil {
		return nil, err
	}
	if c.Version != version || c.Op != "put_admin_businesses_bid" && q.Version != version {
		return nil, core.Stale()
	}
	var err error
	switch c.Op {
	case "put_admin_businesses_bid":
		_, err = c.Tx.Exec(ctx, "update businesses set suspended=not $2,version=version+1 where id=$1", bid, q.Enabled)
	case "put_owner_bid_publication":
		if q.Published {
			var ok bool
			err = c.Tx.QueryRow(ctx, `select not suspended and coalesce(trim(address),'')<>'' and lat is not null and lon is not null and
     exists(select from hours where bid=b.id and sid=s.id)
     and (exists(select from forms where bid=b.id and active) or exists(select from offerings o join services v on v.bid=o.bid and v.id=o.service where o.bid=b.id and o.sid=s.id and v.active))
     and exists(select from grants where bid=b.id and starts<=$2 and ends+(case when b.published then interval '168 hours' else interval '0 hours' end)>$2)
     from businesses b join specialists s on b.id=s.bid and b.owner_id=s.actor and s.active where b.id=$1`, bid, c.Now()).Scan(&ok)
			if err != nil {
				return nil, err
			}
			if !ok {
				return nil, core.Fail(409, "NOT_READY", "نشانی، موقعیت، برنامه کاری، روش رزرو و اشتراک را بررسی کن.")
			}
		}
		_, err = c.Tx.Exec(ctx, "update businesses set published=$2,calendar_open=$3,version=version+1 where id=$1", bid, q.Published, q.CalendarOpen)
	default:
		if (q.Lat == nil) != (q.Lon == nil) {
			return nil, core.Invalid()
		}
		if err = validImage(ctx, c, q.Avatar, "avatar"); err != nil {
			return nil, err
		}
		_, err = c.Tx.Exec(ctx, `update businesses set address=coalesce(nullif($2,''),address),bio=coalesce(nullif($3,''),bio),
   avatar=coalesce(nullif($4,'')::uuid,avatar),lat=coalesce($5,lat),lon=coalesce($6,lon),version=version+1 where id=$1`, bid, q.Address, q.Bio, q.Avatar, q.Lat, q.Lon)
	}
	if err != nil {
		return nil, err
	}
	if err = c.Audit(ctx, "business:"+c.Params["bid"], object{"version": version + 1}); err != nil {
		return nil, err
	}
	return business(ctx, c)
}

func page(ctx context.Context, c *core.Call) (any, error) {
	preview := c.Op == "get_owner_bid_preview"
	if !preview {
		var bid int64
		if err := c.Tx.QueryRow(ctx, "select id from businesses where slug=$1 and published and not suspended for share", c.Params["slug"]).Scan(&bid); err != nil {
			return nil, err
		}
		c.Params["bid"] = fmt.Sprint(bid)
	}
	bid := c.Num("bid")
	b, err := one(ctx, c, summary+"where b.id=$2 and s.active", c.Now(), bid)
	if err != nil {
		return nil, err
	}
	if !preview && b["status"] != "active" && b["status"] != "grace" {
		return nil, core.Missing()
	}
	p, err := profile(ctx, c)
	if err != nil {
		return nil, err
	}
	policy, err := activeRules(ctx, c)
	if err != nil {
		return nil, err
	}
	if !preview && (policy.blocks(b) || policy.blocks(p)) {
		return nil, core.Missing()
	}
	if c.Op == "get_pages_slug_posts" {
		items, err := list(ctx, c, postSQL+" where bid=$1 and visible and not deleted order by id desc limit 51 offset $2", bid, c.Offset)
		return policy.filter(items), err
	}
	reviews, err := list(ctx, c, `select jsonb_strip_nulls(jsonb_build_object('stars',stars,'body',body,'reply',reply)) from reviews where bid=$1 and not hidden order by booking_id desc`, bid)
	if err != nil {
		return nil, err
	}
	reviews = policy.filter(reviews)
	if c.Op == "get_pages_slug_reviews" {
		return reviews[min(c.Offset, len(reviews)):min(c.Offset+51, len(reviews))], nil
	}
	items, err := list(ctx, c, serviceSQL+" where v.bid=$1 and v.active order by v.id", bid)
	if err != nil {
		return nil, err
	}
	result := object{"business": b, "sid": b["sid"], "profile": p, "services": policy.filter(items), "count": len(reviews)}
	if len(reviews) > 0 {
		sum := 0.0
		for _, v := range reviews {
			sum += v["stars"].(float64)
		}
		result["rating"] = sum / float64(len(reviews))
	}
	form, err := one(ctx, c, `select jsonb_build_object('version',version,'questions',questions,'active',active) from forms where bid=$1 and active`, bid)
	if err == nil && !policy.blocks(form) {
		result["form"] = form
	} else if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	return result, nil
}
func target(c *core.Call, k string) string {
	return strings.Join([]string{k, c.Params["bid"], c.Params[k]}, ":")
}
