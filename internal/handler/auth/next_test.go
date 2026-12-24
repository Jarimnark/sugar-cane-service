package authhandler

import "testing"

func TestSafeNext(t *testing.T) {
	cases := map[string]string{
		"":                   "/",
		"/games/abc?x=1":     "/games/abc?x=1",
		"https://evil.test":  "/",
		"//evil.test":        "/",
		"/\\evil.test":       "/",
		"/ok\r\nSet-Cookie:": "/",
		"settings":           "/",
	}
	for in, want := range cases {
		if got := safeNext(in); got != want {
			t.Errorf("safeNext(%q) = %q, want %q", in, got, want)
		}
	}
}
