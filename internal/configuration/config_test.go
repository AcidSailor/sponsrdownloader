package configuration

import (
	"encoding/base64"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestCheckExpiry(t *testing.T) {
	now := time.Unix(100, 0)
	jwt := func(payload string) string {
		return "header." + base64.RawURLEncoding.EncodeToString(
			[]byte(payload),
		) + ".secret"
	}
	for _, token := range []string{"opaque", "a.!.c", jwt("{}"), jwt("bad"), jwt(`{"exp":101}`)} {
		require.NoError(t, checkExpiry(token, now))
	}
	for _, token := range []string{jwt(`{"exp":99}`), jwt(`{"exp":100}`)} {
		err := checkExpiry(token, now)
		require.ErrorContains(t, err, "BEARER_TOKEN expired")
		require.NotContains(t, err.Error(), "secret")
	}
}

func TestCookieValue(t *testing.T) {
	g := Globals{
		SessionCookieName:  "SESS",
		SessionCookieValue: "SESS=s%3Avalue==",
	}
	require.Equal(t, "s%3Avalue==", g.CookieValue())
	g.SessionCookieValue = "s%3Avalue=="
	require.Equal(t, "s%3Avalue==", g.CookieValue())
	g.SessionCookieName = "custom"
	g.SessionCookieValue = "custom=abc"
	require.Equal(t, "abc", g.CookieValue())
	g.SessionCookieValue = "custom=abc; other=private"
	require.ErrorContains(t, g.Validate(), "one nonempty session cookie")
}
