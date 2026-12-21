package episode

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
		{name: "canonical web.podwise.ai", input: "https://web.podwise.ai/episodes/7360326", want: 7360326},
		{name: "canonical with trailing slash", input: "https://web.podwise.ai/episodes/7360326/", want: 7360326},
		{name: "canonical with locate query", input: "https://web.podwise.ai/episodes/7360326?locate=120", want: 7360326},
		{name: "canonical with locate and follow query", input: "https://web.podwise.ai/episodes/7360326?locate=120&follow=1", want: 7360326},
		{name: "canonical episode chat", input: "https://web.podwise.ai/episodes/7360326/chat", want: 7360326},
		{name: "canonical episode chat with trailing slash", input: "https://web.podwise.ai/episodes/7360326/chat/", want: 7360326},
		{name: "canonical beta-web.podwise.ai", input: "https://beta-web.podwise.ai/episodes/42", want: 42},
		{name: "canonical uppercase host", input: "https://WEB.PODWISE.AI/episodes/42", want: 42},

		// Legacy /dashboard/episodes/<seq> routes across all allowed hosts
		{name: "legacy web.podwise.ai", input: "https://web.podwise.ai/dashboard/episodes/7360326", want: 7360326},
		{name: "legacy beta-web.podwise.ai", input: "https://beta-web.podwise.ai/dashboard/episodes/7360326", want: 7360326},
		{name: "legacy app.podwise.ai", input: "https://app.podwise.ai/dashboard/episodes/7360326", want: 7360326},
		{name: "legacy beta-app.podwise.ai", input: "https://beta-app.podwise.ai/dashboard/episodes/7360326", want: 7360326},
		{name: "legacy podwise.ai", input: "https://podwise.ai/dashboard/episodes/7360326", want: 7360326},
		{name: "legacy beta.podwise.ai", input: "https://beta.podwise.ai/dashboard/episodes/7360326", want: 7360326},
		{name: "legacy with query params", input: "https://app.podwise.ai/dashboard/episodes/7360326?locate=90", want: 7360326},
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
		{name: "http scheme", input: "http://web.podwise.ai/episodes/7360326"},
		{name: "unknown host", input: "https://evil.com/episodes/7360326"},
		{name: "host suffix spoof", input: "https://web.podwise.ai.evil.com/episodes/7360326"},
		{name: "non-default port", input: "https://web.podwise.ai:8443/episodes/7360326"},
		{name: "userinfo in url", input: "https://user@web.podwise.ai/episodes/7360326"},
		{name: "podcast path", input: "https://web.podwise.ai/podcasts/386"},
		{name: "legacy podcast path", input: "https://app.podwise.ai/dashboard/podcasts/386"},
		{name: "unknown subpath", input: "https://web.podwise.ai/episodes/7360326/transcript"},
		{name: "legacy chat subpath", input: "https://app.podwise.ai/dashboard/episodes/7360326/chat"},
		{name: "missing id", input: "https://web.podwise.ai/episodes/"},
		{name: "non-numeric id", input: "https://web.podwise.ai/episodes/abc123"},
		{name: "newId path", input: "https://app.podwise.ai/dashboard/episodes/i/abc123"},
		{name: "zero id", input: "https://web.podwise.ai/episodes/0"},
		{name: "negative id", input: "https://web.podwise.ai/episodes/-5"},
		{name: "plain integer", input: "7360326"},
		{name: "empty string", input: ""},
	}

	for _, tc := range invalid {
		t.Run("invalid/"+tc.name, func(t *testing.T) {
			_, err := ParseSeq(tc.input)
			if err == nil {
				t.Fatalf("ParseSeq(%q) expected error, got nil", tc.input)
			}
			if !strings.Contains(err.Error(), "https://web.podwise.ai/episodes/<id>") {
				t.Errorf("ParseSeq(%q) error %q missing canonical hint", tc.input, err.Error())
			}
		})
	}
}

func TestBuildEpisodeURL(t *testing.T) {
	got := BuildEpisodeURL(7360326)
	want := "https://web.podwise.ai/episodes/7360326"
	if got != want {
		t.Fatalf("BuildEpisodeURL(7360326) = %q, want %q", got, want)
	}
}
