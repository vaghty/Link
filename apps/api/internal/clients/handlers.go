package clients

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/vaghty/Link/apps/api/internal/core"
)

type Handlers struct {
	store *ClientStore
}

func NewHandlers(keys *CryptoKeys) *Handlers {
	return &Handlers{store: NewClientStore(keys)}
}

func (h *Handlers) Handle(ctx context.Context, c *core.Call) (any, error) {
	switch c.Op {
	case "get_owner_bid_clients":
		return h.list(ctx, c)
	case "post_owner_bid_clients":
		return h.create(ctx, c)
	case "post_owner_bid_clients_search":
		return h.search(ctx, c)
	case "get_owner_bid_clients_client":
		return h.get(ctx, c)
	case "put_owner_bid_clients_client":
		return h.update(ctx, c)
	case "post_owner_bid_clients_client_archive":
		return h.archive(ctx, c)
	case "post_owner_bid_clients_client_restore":
		return h.restore(ctx, c)
	default:
		return nil, core.Missing()
	}
}

func (h *Handlers) list(ctx context.Context, c *core.Call) (any, error) {
	bid := c.Num("bid")
	cursor := int64(0)
	if v := c.Params["cursor"]; v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			cursor = n
		}
	}
	limit := 20
	if v := c.Params["limit"]; v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 50 {
			limit = n
		}
	}
	query := c.Params["q"]
	return h.store.List(ctx, c, bid, cursor, limit, query)
}

func (h *Handlers) create(ctx context.Context, c *core.Call) (any, error) {
	bid := c.Num("bid")
	var input CreateClientInput
	if err := json.Unmarshal(c.Body, &input); err != nil {
		return nil, core.Invalid()
	}
	if err := h.authorizeOwner(ctx, c, bid); err != nil {
		return nil, err
	}
	return h.store.Create(ctx, c, bid, c.Actor, input)
}

func (h *Handlers) search(ctx context.Context, c *core.Call) (any, error) {
	bid := c.Num("bid")
	var input SearchClientsInput
	if err := json.Unmarshal(c.Body, &input); err != nil {
		return nil, core.Invalid()
	}
	if err := h.authorizeOwner(ctx, c, bid); err != nil {
		return nil, err
	}
	if input.Mobile != "" {
		return h.store.SearchByMobile(ctx, c, bid, input.Mobile)
	}
	cursor := input.Cursor
	if cursor == 0 {
		if v := c.Params["cursor"]; v != "" {
			if n, err := strconv.ParseInt(v, 10, 64); err == nil {
				cursor = n
			}
		}
	}
	limit := input.Limit
	if limit == 0 {
		if v := c.Params["limit"]; v != "" {
			if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 50 {
				limit = n
			}
		}
	}
	if limit == 0 {
		limit = 20
	}
	query := input.Query
	if query == "" {
		query = c.Params["q"]
	}
	return h.store.List(ctx, c, bid, cursor, limit, query)
}

func (h *Handlers) get(ctx context.Context, c *core.Call) (any, error) {
	bid := c.Num("bid")
	id := c.Num("client")
	if err := h.authorizeOwner(ctx, c, bid); err != nil {
		return nil, err
	}
	return h.store.GetDetail(ctx, c, bid, id)
}

func (h *Handlers) update(ctx context.Context, c *core.Call) (any, error) {
	bid := c.Num("bid")
	id := c.Num("client")
	var input UpdateClientInput
	if err := json.Unmarshal(c.Body, &input); err != nil {
		return nil, core.Invalid()
	}
	if err := h.authorizeOwner(ctx, c, bid); err != nil {
		return nil, err
	}
	return h.store.Update(ctx, c, bid, id, input)
}

func (h *Handlers) archive(ctx context.Context, c *core.Call) (any, error) {
	bid := c.Num("bid")
	id := c.Num("client")
	var input struct{ Version int `json:"version"` }
	if err := json.Unmarshal(c.Body, &input); err != nil {
		return nil, core.Invalid()
	}
	if err := h.authorizeOwner(ctx, c, bid); err != nil {
		return nil, err
	}
	return h.store.Archive(ctx, c, bid, id, input.Version)
}

func (h *Handlers) restore(ctx context.Context, c *core.Call) (any, error) {
	bid := c.Num("bid")
	id := c.Num("client")
	var input struct{ Version int `json:"version"` }
	if err := json.Unmarshal(c.Body, &input); err != nil {
		return nil, core.Invalid()
	}
	if err := h.authorizeOwner(ctx, c, bid); err != nil {
		return nil, err
	}
	return h.store.Restore(ctx, c, bid, id, input.Version)
}

func (h *Handlers) authorizeOwner(ctx context.Context, c *core.Call, bid int64) error {
	var owner int64
	err := c.Tx.QueryRow(ctx, `SELECT owner_id FROM businesses WHERE id=$1`, bid).Scan(&owner)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return core.Missing()
		}
		return err
	}
	if owner != c.Actor {
		return core.Missing()
	}
	return nil
}

func Register(keys *CryptoKeys) map[string]core.Handler {
	h := NewHandlers(keys)
	return map[string]core.Handler{
		"get_owner_bid_clients":                  h.Handle,
		"post_owner_bid_clients":                 h.Handle,
		"post_owner_bid_clients_search":          h.Handle,
		"get_owner_bid_clients_client":           h.Handle,
		"put_owner_bid_clients_client":           h.Handle,
		"post_owner_bid_clients_client_archive":  h.Handle,
		"post_owner_bid_clients_client_restore":  h.Handle,
	}
}