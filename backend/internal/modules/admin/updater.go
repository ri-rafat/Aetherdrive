// Phase 13: built-in update checker — GitHub latest release (or
// UPDATE_CHECK_URL for offline/mock testing), 12h in-memory cache, one
// deduplicated admin alert per new version. Failures are silent.
package admin

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"aetherdrive/internal/modules/health"
	"aetherdrive/internal/pkg/notifier"
	"aetherdrive/internal/pkg/response"
)

const (
	updateCheckTTL     = 12 * time.Hour
	updateForceMinGap  = 30 * time.Second
	defaultUpdateURL   = "https://api.github.com/repos/ri-rafat/Aetherdrive/releases/latest"
	updateCommandLinux = "curl -fsSL https://raw.githubusercontent.com/ri-rafat/Aetherdrive/main/deploy/install.sh | sudo bash -s -- --update"
	updateCmdDocker    = "docker compose pull && docker compose up -d"
	releasesURL        = "https://github.com/ri-rafat/Aetherdrive/releases"
)

// UpdateStatus is the cached update-check payload (GET /system/update-status).
type UpdateStatus struct {
	CurrentVersion      string   `json:"current_version"`
	LatestVersion       string   `json:"latest_version"`
	UpdateAvailable     bool     `json:"update_available"`
	ReleaseURL          string   `json:"release_url"`
	ReleaseNotes        string   `json:"release_notes"`
	ReleaseSummary      string   `json:"release_summary"`
	ReleaseHighlights   []string `json:"release_highlights"`
	PublishedAt         string   `json:"published_at"`
	CheckedAt           string   `json:"checked_at"`
	CheckError          string   `json:"check_error"`
	Disabled            bool     `json:"disabled"`
	UpdateCommandLinux  string   `json:"update_command_linux"`
	UpdateCommandDocker string   `json:"update_command_docker"`
}

type githubRelease struct {
	TagName     string `json:"tag_name"`
	HTMLURL     string `json:"html_url"`
	Body        string `json:"body"`
	PublishedAt string `json:"published_at"`
}

func updateCheckDisabled() bool {
	v := strings.TrimSpace(os.Getenv("UPDATE_CHECK_DISABLED"))
	return v == "1" || strings.EqualFold(v, "true") || strings.EqualFold(v, "yes")
}
func updateCheckURL() string {
	if v := strings.TrimSpace(os.Getenv("UPDATE_CHECK_URL")); v != "" {
		return v
	}
	return defaultUpdateURL
}
func defaultUpdateStatus() UpdateStatus {
	return UpdateStatus{
		CurrentVersion: health.Version, LatestVersion: health.Version,
		ReleaseURL: releasesURL, Disabled: updateCheckDisabled(),
		ReleaseHighlights:  []string{},
		UpdateCommandLinux: updateCommandLinux, UpdateCommandDocker: updateCmdDocker,
	}
}

// compareSemver: -1 when a<b, 0 when equal, +1 when a>b (leading "v" and
// pre-release/build suffixes ignored). Versions are padded to 3 components.
func compareSemver(a, b string) int {
	pa, pb := parseSemver(a), parseSemver(b)
	for i := 0; i < 3; i++ {
		if pa[i] != pb[i] {
			if pa[i] < pb[i] {
				return -1
			}
			return 1
		}
	}
	return 0
}

func parseSemver(v string) []int {
	v = strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(v), "v"), "V")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	out := []int{0, 0, 0}
	for i, p := range strings.Split(v, ".") {
		if i < 3 {
			out[i], _ = strconv.Atoi(strings.TrimSpace(p))
		}
	}
	return out
}

func truncateRunes(s string, max int) string {
	if r := []rune(s); len(r) > max {
		return string(r[:max])
	}
	return s
}

// truncateAtWord cuts s to <=max runes at a word boundary. A trailing
// token is always kept whole or dropped whole — never a partial word/URL.
// When truncation happens the result ends with "…" and any dangling
// punctuation (" ,;:-") is trimmed first, so a summary never ends with
// an awkward trailing comma. The ellipsis counts toward the rune budget.
func truncateAtWord(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max < 2 {
		return ""
	}
	cut := string(r[:max-1])
	if r[max-1] != ' ' && !strings.HasSuffix(cut, " ") {
		i := strings.LastIndex(cut, " ")
		if i < 0 {
			return ""
		}
		cut = cut[:i]
	}
	cut = strings.TrimRight(strings.TrimSpace(cut), " ,;:-")
	if cut == "" {
		return ""
	}
	return cut + "…"
}

// cleanReleaseHighlights extracts a <=180-rune one-sentence summary plus
// up to 5 highlights (each <=140 runes) from raw release Markdown. Fenced
// code blocks and Markdown syntax are stripped (see updater_highlights.go);
// the UI shows dedicated copyable update commands instead of shell dumps.
func cleanReleaseHighlights(body string) (string, []string) {
	var bullets, prose []string
	for _, l := range cleanReleaseLines(body) {
		switch {
		case l.bullet:
			bullets = append(bullets, l.text)
		case !l.header:
			prose = append(prose, l.text)
		}
	}
	summary := ""
	if len(prose) > 0 {
		summary = truncateAtWord(firstSentence(prose[0]), 180)
	} else if len(bullets) > 0 {
		summary = truncateAtWord(bullets[0], 180)
	}
	candidates := bullets
	if len(candidates) == 0 {
		candidates = prose
	}
	highlights := []string{}
	for _, c := range candidates {
		if h := truncateAtWord(firstSentence(c), 140); h != "" && h != summary && len(highlights) < 5 {
			highlights = append(highlights, h)
		}
	}
	return summary, highlights
}

// GetUpdateStatus returns the cached status (never fetches).
func (s *Service) GetUpdateStatus() UpdateStatus {
	s.updateMu.Lock()
	defer s.updateMu.Unlock()
	if s.updateCache != nil {
		return *s.updateCache
	}
	return defaultUpdateStatus()
}

// CheckForUpdate fetches fresh info unless a fresh (<12h) cache hit serves
// it. force=true bypasses the TTL but is rate-limited to 1×/30s.
func (s *Service) CheckForUpdate(ctx context.Context, force bool) UpdateStatus {
	now := time.Now().UTC()
	s.updateMu.Lock()
	if s.updateCache != nil {
		if force && !s.updateLastForce.IsZero() && now.Sub(s.updateLastForce) < updateForceMinGap {
			cached := *s.updateCache
			s.updateMu.Unlock()
			return cached
		}
		if !force && s.updateCache.CheckedAt != "" {
			if t, err := time.Parse(time.RFC3339, s.updateCache.CheckedAt); err == nil && now.Sub(t) < updateCheckTTL {
				cached := *s.updateCache
				s.updateMu.Unlock()
				return cached
			}
		}
	}
	if force {
		s.updateLastForce = now
	}
	s.updateMu.Unlock()
	st := s.fetchUpdateStatus(ctx)
	s.updateMu.Lock()
	s.updateCache = &st
	s.updateMu.Unlock()
	if st.UpdateAvailable && s.notify != nil && st.CheckError == "" {
		s.notify.NotifyDeduplicated(ctx, notifier.Entry{
			Audience: "admin", Category: "system", Severity: "info",
			Title:     "Update available: AetherDrive " + st.LatestVersion,
			Body:      "You are running v" + st.CurrentVersion + ". Open About AetherDrive for the 1-command update.",
			ActionURL: "system:about", DedupKey: "app_update:" + st.LatestVersion,
		})
	}
	return st
}

func (s *Service) fetchUpdateStatus(ctx context.Context) UpdateStatus {
	st := defaultUpdateStatus()
	st.CheckedAt = time.Now().UTC().Format(time.RFC3339)
	fail := func(msg string) UpdateStatus { st.CheckError = truncateRunes(msg, 200); return st }
	if st.Disabled {
		return fail("update checks are disabled")
	}
	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, updateCheckURL(), nil)
	if err != nil {
		return fail(err.Error())
	}
	req.Header.Set("User-Agent", fmt.Sprintf("AetherDrive/%s", health.Version))
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := client.Do(req)
	if err != nil {
		return fail(err.Error())
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fail(fmt.Sprintf("update check failed: HTTP %d", resp.StatusCode))
	}
	var rel githubRelease
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<18)).Decode(&rel); err != nil {
		return fail(err.Error())
	}
	if rel.TagName == "" {
		return fail("update check failed: empty release tag")
	}
	st.LatestVersion = rel.TagName
	st.UpdateAvailable = compareSemver(st.CurrentVersion, rel.TagName) < 0
	st.ReleaseNotes = cleanReleaseNotes(rel.Body)
	st.ReleaseSummary, st.ReleaseHighlights = cleanReleaseHighlights(rel.Body)
	st.PublishedAt = rel.PublishedAt
	st.ReleaseURL = rel.HTMLURL
	if st.ReleaseURL == "" {
		st.ReleaseURL = releasesURL + "/tag/" + rel.TagName
	}
	return st
}

// StartUpdateChecker: first check 60s after boot, then every 12h; stops on ctx.Done().
func StartUpdateChecker(ctx context.Context, svc *Service) {
	go func() {
		t := time.NewTimer(60 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				svc.CheckForUpdate(ctx, false)
				t.Reset(updateCheckTTL)
			}
		}
	}()
}

// GetUpdateStatusHandler handles GET /api/v1/system/update-status (any auth user).
func (h *Handler) GetUpdateStatusHandler(w http.ResponseWriter, req *http.Request) {
	response.OK(w, h.svc.GetUpdateStatus())
}

// CheckUpdateHandler handles POST /api/v1/admin/system/check-update (admin).
func (h *Handler) CheckUpdateHandler(w http.ResponseWriter, req *http.Request) {
	response.OK(w, h.svc.CheckForUpdate(req.Context(), true))
}
