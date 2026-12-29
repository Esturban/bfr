package main

import "testing"

func TestIsLink(t *testing.T) {
	cases := map[string]bool{
		"https://example.com/deck.pdf": true,
		"http://example.com/deck.pdf":  true,
		"HTTPS://example.com/deck.pdf": true,
		"./deck.pdf":                   false,
		"/tmp/https/deck.pdf":          false,
	}
	for arg, want := range cases {
		if got := isLink(arg); got != want {
			t.Errorf("isLink(%q) = %t, want %t", arg, got, want)
		}
	}
}

func TestDocumentTitle(t *testing.T) {
	cases := map[string]string{
		"/tmp/one laptop.pdf":                        "one laptop",
		"https://example.com/images/deck-one.pdf":    "deck-one",
		"https://example.com/images/one%20deck.pdf":  "one deck",
		"https://example.com/images/deck.pdf?raw=1":  "deck",
		"https://example.com/images/deck.v2.pdf#top": "deck.v2",
	}
	for ref, want := range cases {
		if got := documentTitle(ref); got != want {
			t.Errorf("documentTitle(%q) = %q, want %q", ref, got, want)
		}
	}
}

func TestCheckDocumentLinks(t *testing.T) {
	const pdf, cover = "https://example.com/deck.pdf", "https://example.com/deck.jpg"
	cases := []struct {
		name, doc, thumb string
		ok               bool
	}{
		{"both https", pdf, cover, true},
		{"no cover", pdf, "", false},
		{"http pdf", "http://example.com/deck.pdf", cover, false},
		{"http cover", pdf, "http://example.com/deck.jpg", false},
		{"cover is a local file", pdf, "./deck.jpg", false},
		{"no host", "https:///deck.pdf", cover, false},
	}
	for _, c := range cases {
		if err := checkDocumentLinks(c.doc, c.thumb); (err == nil) != c.ok {
			t.Errorf("%s: checkDocumentLinks(%q, %q) = %v, want ok=%t", c.name, c.doc, c.thumb, err, c.ok)
		}
	}
}

// Buffer requires url, thumbnailUrl and title together on a document asset.
func TestDocumentAssetCarriesAllThreeFields(t *testing.T) {
	assets := documentAsset("https://example.com/deck.pdf", "https://example.com/deck.jpg", "deck")
	if len(assets) != 1 {
		t.Fatalf("got %d assets, want 1", len(assets))
	}
	doc, ok := assets[0]["document"].(map[string]string)
	if !ok {
		t.Fatalf("asset is not a document: %v", assets[0])
	}
	want := map[string]string{"url": "https://example.com/deck.pdf", "thumbnailUrl": "https://example.com/deck.jpg", "title": "deck"}
	for k, v := range want {
		if doc[k] != v {
			t.Errorf("document[%q] = %q, want %q", k, doc[k], v)
		}
	}
}
