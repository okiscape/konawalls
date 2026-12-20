package utils

import (
	"net/url"
	"testing"
)

func TestExtractPostID(t *testing.T) {
	cases := []struct {
		raw      string
		template string
		want     int
	}{
		{"https://konachan.com/post/show/123456", "/post/show/{id}", 123456},
		{"https://konachan.com/post/show/123456/some-tags", "/post/show/{id}", 123456},
		{"https://danbooru.donmai.us/posts/42", "/posts/{id}", 42},
		{"https://danbooru.donmai.us/posts/42.json", "/posts/{id}", 42},
		{"https://gelbooru.com/index.php?page=post&s=view&id=99", "/index.php?page=post&s=view&id={id}", 99},
		{"https://safebooru.org/index.php?page=post&s=view&id=7&foo=1", "/index.php?page=post&s=view&id={id}", 7},
	}
	for _, c := range cases {
		u, err := url.Parse(c.raw)
		if err != nil {
			t.Fatal(err)
		}
		got, ok := extractPostID(u, c.template)
		if c.want == 0 {
			if ok {
				t.Errorf("%s: expected no id, got %d", c.raw, got)
			}
			continue
		}
		if !ok || got != c.want {
			t.Errorf("%s: got %d ok=%v, want %d", c.raw, got, ok, c.want)
		}
	}
}

func TestLooksLikeImageURL(t *testing.T) {
	if !LooksLikeImageURL("https://files.yande.re/jpeg/abc/foo.jpg") {
		t.Fatal("expected jpg url to look like image")
	}
	if LooksLikeImageURL("https://konachan.com/post/show/1") {
		t.Fatal("post url should not look like image")
	}
}

func TestMatchPostURLPresets(t *testing.T) {
	cases := []struct {
		raw      string
		provider string
		id       int
	}{
		{"https://konachan.net/post/show/1/konata", "konachan", 1},
		{"https://yande.re/post/show/2", "yandere", 2},
		{"https://danbooru.donmai.us/posts/3", "danbooru", 3},
		{"https://safebooru.org/index.php?page=post&s=view&id=4", "safebooru", 4},
		{"https://gelbooru.com/index.php?page=post&s=view&id=5", "gelbooru", 5},
	}
	for _, c := range cases {
		pc, id, err := MatchPostURL(c.raw, &Config{}, "", nil)
		if err != nil {
			t.Errorf("%s: %v", c.raw, err)
			continue
		}
		if pc.Name != c.provider || id != c.id {
			t.Errorf("%s: got %s #%d, want %s #%d", c.raw, pc.Name, id, c.provider, c.id)
		}
	}
}
