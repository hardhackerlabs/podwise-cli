package podcast

import (
	"strings"
	"testing"
)

func TestParseSeq(t *testing.T) {
	valid := []struct {
		name  string
		input string
		want  int
	}{
		// Canonical web.podwise.ai routes
		{name: "canonical web.podwise.ai", input: "https://web.podwise.ai/podcasts/386", want: 386},
		{name: "canonical with trailing slash", input: "https://web.podwise.ai/podcasts/386/", want: 386},
		{name: "canonical with query params", input: "https://web.podwise.ai/podcasts/386?ref=share", want: 386},
		{name: "canonical beta-web.podwise.ai", input: "https://beta-web.podwise.ai/podcasts/42", want: 42},
		{name: "canonical uppercase host", input: "https://WEB.PODWISE.AI/podcasts/42", want: 42},

		// Legacy /dashboard/podcasts/<seq> routes across all allowed hosts
		{name: "legacy web.podwise.ai", input: "https://web.podwise.ai/dashboard/podcasts/386", want: 386},
		{name: "legacy beta-web.podwise.ai", input: "https://beta-web.podwise.ai/dashboard/podcasts/386", want: 386},
		{name: "legacy app.podwise.ai", input: "https://app.podwise.ai/dashboard/podcasts/386", want: 386},
		{name: "legacy beta-app.podwise.ai", input: "https://beta-app.podwise.ai/dashboard/podcasts/386", want: 386},
		{name: "legacy podwise.ai", input: "https://podwise.ai/dashboard/podcasts/386", want: 386},
		{name: "legacy beta.podwise.ai", input: "https://beta.podwise.ai/dashboard/podcasts/386", want: 386},
	}

	for _, tc := range valid {
		t.Run("valid/"+tc.name, func(t *testing.T) {
			got, err := ParseSeq(tc.input)
			if err != nil {
				t.Fatalf("ParseSeq(%q) unexpected error: %v", tc.input, err)
			}
			if got != tc.want {
				t.Fatalf("ParseSeq(%q) = %d, want %d", tc.input, got, tc.want)
			}
		})
	}

	invalid := []struct {
		name  string
		input string
	}{
		{name: "http scheme", input: "http://web.podwise.ai/podcasts/386"},
		{name: "unknown host", input: "https://evil.com/podcasts/386"},
		{name: "host suffix spoof", input: "https://web.podwise.ai.evil.com/podcasts/386"},
		{name: "non-default port", input: "https://web.podwise.ai:8443/podcasts/386"},
		{name: "userinfo in url", input: "https://user@web.podwise.ai/podcasts/386"},
		{name: "episode path", input: "https://web.podwise.ai/episodes/7360326"},
		{name: "legacy episode path", input: "https://app.podwise.ai/dashboard/episodes/7360326"},
		{name: "extra subpath", input: "https://web.podwise.ai/podcasts/386/episodes"},
		{name: "missing id", input: "https://web.podwise.ai/podcasts/"},
		{name: "non-numeric id", input: "https://web.podwise.ai/podcasts/abc123"},
		{name: "newId path", input: "https://app.podwise.ai/dashboard/podcasts/i/abc123"},
		{name: "zero id", input: "https://web.podwise.ai/podcasts/0"},
		{name: "negative id", input: "https://web.podwise.ai/podcasts/-1"},
		{name: "plain integer", input: "386"},
		{name: "empty string", input: ""},
	}

	for _, tc := range invalid {
		t.Run("invalid/"+tc.name, func(t *testing.T) {
			_, err := ParseSeq(tc.input)
			if err == nil {
				t.Fatalf("ParseSeq(%q) expected error, got nil", tc.input)
			}
			if !strings.Contains(err.Error(), "https://web.podwise.ai/podcasts/<id>") {
				t.Errorf("ParseSeq(%q) error %q missing canonical hint", tc.input, err.Error())
			}
		})
	}
}

func TestBuildPodcastURL(t *testing.T) {
	got := BuildPodcastURL(386)
	want := "https://web.podwise.ai/podcasts/386"
	if got != want {
		t.Fatalf("BuildPodcastURL(386) = %q, want %q", got, want)
	}
}
