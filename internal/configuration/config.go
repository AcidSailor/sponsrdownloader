package configuration

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type Globals struct {
	BearerToken        string        `help:"Bearer token for Sponsr API."             env:"BEARER_TOKEN"         required:"true"`
	SessionCookieName  string        `help:"Session cookie name."                     env:"SESSION_COOKIE_NAME"                  default:"SESS"`
	SessionCookieValue string        `help:"Session cookie value."                    env:"SESSION_COOKIE_VALUE" required:"true"`
	ProjectSlug        string        `help:"Sponsr project slug (e.g. 'greenpig')."   env:"PROJECT_SLUG"         required:"true"`
	ConcurrencyLimit   int           `help:"Max concurrent downloads."                env:"CONCURRENCY_LIMIT"                    default:"10"`
	Timeout            time.Duration `help:"HTTP request timeout."                    env:"TIMEOUT"                              default:"30s"`
	PaginatorLimit     int           `help:"Paginator limit."                         env:"PAGINATOR_LIMIT"                      default:"20"`
	RequestDelay       time.Duration `help:"Min delay between Sponsr API requests."   env:"REQUEST_DELAY"                        default:"250ms"`
	MaxRetries         int           `help:"Retries on HTTP 429 (Too Many Requests)." env:"MAX_RETRIES"                          default:"5"`
	FFmpegTimeout      time.Duration `help:"Timeout for ffmpeg video download."       env:"FFMPEG_TIMEOUT"                       default:"2h"`
	OutputDir          string        `help:"Directory to write downloads into."       env:"OUTPUT_DIR"                           default:"."`
}

// This is an expiry hint only. The API authenticates the token, including
// opaque tokens and JWTs without an exp claim.
func checkExpiry(token string, now time.Time) error {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil
	}
	var claims struct {
		Exp *int64 `json:"exp"`
	}
	if json.Unmarshal(payload, &claims) != nil || claims.Exp == nil {
		return nil
	}
	expiry := time.Unix(*claims.Exp, 0).UTC()
	if !now.Before(expiry) {
		return fmt.Errorf(
			"BEARER_TOKEN expired at %s; refresh it before downloading",
			expiry.Format(time.RFC3339),
		)
	}
	return nil
}

// CookieValue accepts either a bare value or a single name=value pair.
func (g *Globals) CookieValue() string {
	return strings.TrimPrefix(g.SessionCookieValue, g.SessionCookieName+"=")
}

func (g *Globals) Validate() error {
	cookieValue := g.CookieValue()
	if cookieValue == "" || strings.ContainsAny(cookieValue, ";\r\n") {
		return fmt.Errorf(
			"provide one nonempty session cookie, not a Cookie header",
		)
	}
	if err := checkExpiry(g.BearerToken, time.Now()); err != nil {
		return err
	}
	if g.ConcurrencyLimit <= 0 {
		return fmt.Errorf(
			"concurrency-limit must be > 0, got %d",
			g.ConcurrencyLimit,
		)
	}
	if g.PaginatorLimit <= 0 {
		return fmt.Errorf(
			"paginator-limit must be > 0, got %d",
			g.PaginatorLimit,
		)
	}
	if g.Timeout <= 0 {
		return fmt.Errorf("timeout must be > 0, got %s", g.Timeout)
	}
	if g.RequestDelay < 0 {
		return fmt.Errorf("request-delay must be >= 0, got %s", g.RequestDelay)
	}
	if g.MaxRetries < 0 {
		return fmt.Errorf("max-retries must be >= 0, got %d", g.MaxRetries)
	}
	if g.FFmpegTimeout <= 0 {
		return fmt.Errorf("ffmpeg-timeout must be > 0, got %s", g.FFmpegTimeout)
	}
	if g.OutputDir == "" {
		return fmt.Errorf("output-dir must not be empty")
	}
	return nil
}
