package httpapi

import (
	"github.com/vaghty/Link/apps/api/internal/billing"
	"github.com/vaghty/Link/apps/api/internal/calendar"
	"github.com/vaghty/Link/apps/api/internal/core"
	"github.com/vaghty/Link/apps/api/internal/delivery"
	"github.com/vaghty/Link/apps/api/internal/media"
	"github.com/vaghty/Link/apps/api/internal/studio"
	"maps"
)

func Modules() map[string]core.Handler {
	handlers := studio.Handlers()
	for _, group := range []map[string]core.Handler{billing.Handlers(), calendar.Handlers(), delivery.Handlers(), media.Handlers()} {
		maps.Copy(handlers, group)
	}
	return handlers
}
