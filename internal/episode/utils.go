package episode

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/hardhacker/podwise-cli/internal/utils"
)

// ParseSeq extracts the integer episode seq from a podwise episode URL.
// Canonical format: https://web.podwise.ai/episodes/<seq> (also accepts /episodes/<seq>/chat and query params).
// Legacy format:    https://app.podwise.ai/dashboard/episodes/<seq> (and podwise.ai / beta hosts).
func ParseSeq(input string) (int, error) {
	const hint = "(expected https://web.podwise.ai/episodes/<id>)"

	u, err := url.Parse(input)
	if err != nil || u.Scheme != "https" || u.User != nil || !utils.IsPodwiseHost(u.Host) {
		return 0, fmt.Errorf("%q is not a valid podwise episode URL %s", input, hint)
	}

	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	var rawID string
	switch {
	case len(parts) == 2 && parts[0] == "episodes":
		rawID = parts[1]
	case len(parts) == 3 && parts[0] == "episodes" && parts[2] == "chat":
		rawID = parts[1]
	case len(parts) == 3 && parts[0] == "dashboard" && parts[1] == "episodes":
		rawID = parts[2]
	default:
		return 0, fmt.Errorf("%q is not a valid podwise episode URL %s", input, hint)
	}
	if rawID == "" {
		return 0, fmt.Errorf("%q is not a valid podwise episode URL %s", input, hint)
	}

	seq, err := strconv.Atoi(rawID)
	if err != nil || seq <= 0 {
		return 0, fmt.Errorf("episode ID %q is not a positive integer %s", rawID, hint)
	}
	return seq, nil
}

// BuildEpisodeURL builds a canonical podwise episode URL from a sequence number.
func BuildEpisodeURL(seq int) string {
	return fmt.Sprintf("https://web.podwise.ai/episodes/%d", seq)
}

// IsYouTubeURL reports whether rawURL points to a YouTube video.
// Recognised hosts: youtube.com (and www.), youtu.be.
func IsYouTubeURL(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme != "https" {
		return false
	}
	switch u.Hostname() {
	case "youtube.com", "www.youtube.com":
		return u.Query().Get("v") != ""
	case "youtu.be":
		return len(u.Path) > 1
	}
	return false
}

// IsLocalMediaFile reports whether path refers to an existing regular file
// (not a directory or URL). Extension validation is left to episode.Upload
// so that the error message lists all supported formats.
func IsLocalMediaFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// IsXiaoyuzhouURL reports whether rawURL points to a Xiaoyuzhou episode.
func IsXiaoyuzhouURL(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme != "https" {
		return false
	}
	return u.Hostname() == "www.xiaoyuzhoufm.com" && strings.HasPrefix(u.Path, "/episode/")
}

// trimTime removes a leading "00:" hour prefix from a time string only when
// the remainder is still a valid mm:ss[-based] string (contains at least one
// more colon). Examples:
//
//	"00:01:02" → "01:02"
//	"00:00:05" → "00:05"
//	"01:02:03" → "01:02:03"  (hour is non-zero, unchanged)
//	"00:05"    → "00:05"     (already mm:ss, unchanged)
func trimTime(s string) string {
	if strings.HasPrefix(s, "00:") && strings.ContainsRune(s[3:], ':') {
		return s[3:]
	}
	return s
}
