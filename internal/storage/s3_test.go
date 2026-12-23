package storage

import "testing"

func TestKeyFromURL(t *testing.T) {
	const base, bucket = "https://media.hopbu.example/", "hopbu"
	cases := []struct {
		url, key string
		ok       bool
	}{
		{"https://media.hopbu.example/hopbu/avatars/1f.webp", "avatars/1f.webp", true},
		{"https://lh3.googleusercontent.com/a/photo", "", false},                   // Google
		{"https://platform-lookaside.fbsbx.com/platform/profilepic/", "", false},   // Facebook
		{"https://cdn.discordapp.com/avatars/1/2.png", "", false},                  // Discord
		{"https://media.hopbu.example/other-bucket/avatars/1f.webp", "", false},    // other bucket
		{"https://media.hopbu.example/hopbu/banners/1f.webp", "", false},           // not an avatar
		{"https://media.hopbu.example/hopbu/avatars/", "", false},                  // no file
		{"https://media.hopbu.example/hopbu/avatars/../banners/x.webp", "", false}, // path trick
		{"https://media.hopbu.example/hopbu/avatars/x.webp?v=1", "", false},        // query
		{"https://media.hopbu.example.evil.com/hopbu/avatars/x.webp", "", false},   // look-alike host
		{"", "", false},
	}
	for _, tc := range cases {
		key, ok := KeyFromURL(base, bucket, "avatars", tc.url)
		if key != tc.key || ok != tc.ok {
			t.Errorf("KeyFromURL(%q) = %q, %v; want %q, %v", tc.url, key, ok, tc.key, tc.ok)
		}
	}
	if _, ok := KeyFromURL("", bucket, "avatars", "/hopbu/avatars/x.webp"); ok {
		t.Error("no base must match nothing")
	}
}

// PutObject and KeyForURL must agree on the URL shape.
func TestKeyForURLMatchesPutObjectURL(t *testing.T) {
	for _, c := range []*Client{
		{bucket: "hopbu", publicBase: "https://media.example", endpoint: "http://minio:9000"},
		{bucket: "hopbu", endpoint: "http://127.0.0.1:9100"},
	} {
		url := c.urlBase() + "/" + c.bucket + "/avatars/abc.webp"
		if key, ok := c.KeyForURL(url, "avatars"); !ok || key != "avatars/abc.webp" {
			t.Errorf("KeyForURL(%q) = %q, %v", url, key, ok)
		}
	}
}
