package claude

import (
	"encoding/json"
	"errors"
	"strings"
)

var ErrNoCandidates = errors.New("claude: no candidates parsed")

// ParseCandidates tolerantly extracts the first JSON array of strings from
// the model output (which may include stray prose or whitespace).
func ParseCandidates(out string) ([]string, error) {
	start := strings.Index(out, "[")
	end := strings.LastIndex(out, "]")
	if start < 0 || end < start {
		return nil, ErrNoCandidates
	}
	var cands []string
	if err := json.Unmarshal([]byte(out[start:end+1]), &cands); err != nil {
		return nil, ErrNoCandidates
	}
	cleaned := make([]string, 0, len(cands))
	for _, c := range cands {
		if c = strings.TrimSpace(c); c != "" {
			cleaned = append(cleaned, c)
		}
	}
	if len(cleaned) == 0 {
		return nil, ErrNoCandidates
	}
	return cleaned, nil
}
