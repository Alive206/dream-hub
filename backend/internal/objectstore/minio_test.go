package objectstore

import (
	"strings"
	"testing"
)

func TestBuildObjectKey(t *testing.T) {
	key := buildObjectKey("dreams/images", "cover.png", "image/png")
	if !strings.HasPrefix(key, "dreams/images/") {
		t.Fatalf("expected prefix dreams/images/, got %q", key)
	}
	if !strings.HasSuffix(key, ".png") {
		t.Fatalf("expected .png suffix, got %q", key)
	}
}

func TestObjectURLWithPublicBase(t *testing.T) {
	client := &MinIOClient{
		bucket:        "dream",
		publicBaseURL: "https://cdn.example.com/dream",
	}
	if got := client.ObjectURL("dreams/a.png"); got != "https://cdn.example.com/dream/dreams/a.png" {
		t.Fatalf("unexpected url: %s", got)
	}
}

func TestParseObjectKey(t *testing.T) {
	cases := []struct {
		raw    string
		bucket string
		want   string
	}{
		{"dreams/a.png", "dream", "dreams/a.png"},
		{"https://cdn.example.com/dream/dreams/a.png", "dream", "dreams/a.png"},
		{"/dream/dreams/a.png", "dream", "dreams/a.png"},
	}
	for _, tc := range cases {
		if got := ParseObjectKey(tc.raw, tc.bucket); got != tc.want {
			t.Fatalf("ParseObjectKey(%q) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}
