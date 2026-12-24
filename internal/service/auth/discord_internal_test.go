package authsvc

import "testing"

func TestParseDiscordUser_KeepsOnlyVerifiedEmail(t *testing.T) {
	id, email, name, photo, err := parseDiscordUser([]byte(`{"id":"42","username":"neko","global_name":"Nong Neko","email":"n@x.test","verified":false,"avatar":"abc"}`))
	if err != nil {
		t.Fatal(err)
	}
	if id != "42" || name != "Nong Neko" || email != "" {
		t.Fatalf("got id=%q name=%q email=%q", id, name, email)
	}
	if photo != "https://cdn.discordapp.com/avatars/42/abc.png" {
		t.Fatalf("photo = %q", photo)
	}
	_, email, name, _, _ = parseDiscordUser([]byte(`{"id":"42","username":"neko","email":"n@x.test","verified":true}`))
	if email != "n@x.test" || name != "neko" {
		t.Fatalf("verified email/username fallback: email=%q name=%q", email, name)
	}
}

func TestParseDiscordUser_RequiresID(t *testing.T) {
	if _, _, _, _, err := parseDiscordUser([]byte(`{"username":"x"}`)); err == nil {
		t.Fatal("expected error for missing id")
	}
}
