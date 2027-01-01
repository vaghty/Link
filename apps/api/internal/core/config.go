package core

import (
	"encoding/base64"
	"errors"
	"net"
	"net/url"
	"os"
	"regexp"
	"strings"
)

// __Host- prevents sibling business subdomains from setting parent-domain cookies.
func CookieName(origin, name string) string {
	if strings.HasPrefix(origin, "https://") {
		return "__Host-" + name
	}
	return name
}

type Config struct {
	Origin, AdminOrigin string
	IdentityKey         []byte
	Real                bool
}

var hostname = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z]{2,63}$`)

func validOrigin(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && hostname.MatchString(u.Hostname()) && net.ParseIP(u.Hostname()) == nil && !strings.HasSuffix(u.Hostname(), ".localhost") && u.User == nil && raw == "https://"+u.Host && !strings.Contains(u.Host, "*")
}

// LoadConfig is shared by both processes. Real providers require an explicit
// deployment choice. Missing configuration must never enable synthetic success.
func LoadConfig() (Config, error) {
	c := Config{Origin: os.Getenv("APP_ORIGIN")}
	env := os.Getenv("LINK_ENV")
	switch os.Getenv("LINK_MODE") {
	case "synthetic":
		if env != "" && env != "local" && env != "test" {
			return Config{}, errors.New("synthetic mode is restricted to local tests")
		}
		if c.Origin == "" {
			c.Origin = "http://localhost:3000"
		}
		u, err := url.Parse(c.Origin)
		if err != nil || u.User != nil || (u.Hostname() != "localhost" && u.Hostname() != "127.0.0.1" && u.Hostname() != "::1") || (u.Scheme != "http" && u.Scheme != "https") || c.Origin != u.Scheme+"://"+u.Host {
			return Config{}, errors.New("synthetic origin must be loopback")
		}
		return c, nil
	case "real":
		if (env != "staging" && env != "production") || os.Getenv("LINK_NOW") != "" {
			return Config{}, errors.New("real mode requires deployment environment and wall clock")
		}
	default:
		return Config{}, errors.New("explicit LINK_MODE required")
	}
	c.AdminOrigin = os.Getenv("ADMIN_ORIGIN")
	if !validOrigin(c.Origin) || !validOrigin(c.AdminOrigin) {
		return Config{}, errors.New("HTTPS origins required")
	}
	app, _ := url.Parse(c.Origin)
	admin, _ := url.Parse(c.AdminOrigin)
	if strings.EqualFold(strings.TrimSuffix(app.Hostname(), "."), strings.TrimSuffix(admin.Hostname(), ".")) {
		return Config{}, errors.New("admin requires an independent host")
	}
	key, err := base64.StdEncoding.DecodeString(os.Getenv("LINK_IDENTITY_KEY"))
	if err != nil || len(key) != 32 {
		return Config{}, errors.New("invalid LINK_IDENTITY_KEY")
	}
	c.Real = true
	c.IdentityKey = key
	return c, nil
}
