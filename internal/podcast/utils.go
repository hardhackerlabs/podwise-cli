package podcast

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/hardhacker/podwise-cli/internal/utils"
)

// ParseSeq extracts the integer podcast seq from a podwise podcast URL.
// Canonical format: https://web.podwise.ai/podcasts/<seq>
// Legacy format:    https://app.podwise.ai/dashboard/podcasts/<seq> (and podwise.ai / beta hosts).
func ParseSeq(input string) (int, error) {
	const hint = "(expected https://web.podwise.ai/podcasts/<id>)"

	u, err := url.Parse(input)
	if err != nil || u.Scheme != "https" || u.User != nil || !utils.IsPodwiseHost(u.Host) {
		return 0, fmt.Errorf("%q is not a valid podwise podcast URL %s", input, hint)
	}

	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	var rawID string
	switch {
	case len(parts) == 2 && parts[0] == "podcasts":
		rawID = parts[1]
	case len(parts) == 3 && parts[0] == "dashboard" && parts[1] == "podcasts":
		rawID = parts[2]
	default:
		return 0, fmt.Errorf("%q is not a valid podwise podcast URL %s", input, hint)
	}
	if rawID == "" {
		return 0, fmt.Errorf("%q is not a valid podwise podcast URL %s", input, hint)
	}

	seq, err := strconv.Atoi(rawID)
	if err != nil || seq <= 0 {
		return 0, fmt.Errorf("podcast ID %q is not a positive integer %s", rawID, hint)
	}
	return seq, nil
}

// BuildPodcastURL builds a canonical podwise podcast URL from a sequence number.
func BuildPodcastURL(seq int) string {
	return fmt.Sprintf("https://web.podwise.ai/podcasts/%d", seq)
}
