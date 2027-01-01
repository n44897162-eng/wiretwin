// Package notify sends regression alerts (diff or baseline degradation) to
// webhooks in generic JSON or Slack Block Kit formats, with built-in SSRF
// protection against link-local/metadata and private IP targets.
package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/n44897162-eng/wiretwin/internal/diff"
	"github.com/n44897162-eng/wiretwin/internal/trend"
)

type Options struct {
	URL          string
	Format       string // "json" | "slack" (auto-detected when empty)
	AllowPrivate bool   // allow loopback / RFC1918 private IPs (metadata/link-local remain blocked)
	Timeout      time.Duration
}

type Event struct {
	Event       string        `json:"event"`
	Status      string        `json:"status"` // "regression" | "ok"
	Title       string        `json:"title"`
	Session     string        `json:"session,omitempty"`
	TargetA     string        `json:"target_a,omitempty"`
	TargetB     string        `json:"target_b,omitempty"`
	HealthScore int           `json:"health_score,omitempty"`
	Regressions int           `json:"regressions"`
	Breaking    int           `json:"breaking,omitempty"`
	NoiseMasked int           `json:"noise_masked,omitempty"`
	Details     string        `json:"details,omitempty"`
	TopFindings []FindingNote `json:"top_findings,omitempty"`
	Timestamp   string        `json:"timestamp"`
}

type FindingNote struct {
	Category string `json:"category"`
	Method   string `json:"method,omitempty"`
	Path     string `json:"path"`
	Message  string `json:"message"`
}

func EventFromDiff(res *diff.Result) Event {
	status := "ok"
	title := fmt.Sprintf("WireTwin Diff PASSED · %s (health %d/100)", res.SessionName, res.Summary.HealthScore)
	if res.Summary.Regressions > 0 {
		status = "regression"
		title = fmt.Sprintf("WireTwin Diff REGRESSION · %s (%d active, health %d/100)", res.SessionName, res.Summary.Regressions, res.Summary.HealthScore)
	}
	top := make([]FindingNote, 0, min(5, len(res.Findings)))
	for i := 0; i < len(res.Findings) && i < 5; i++ {
		f := res.Findings[i]
		top = append(top, FindingNote{
			Category: f.Category,
			Method:   f.Method,
			Path:     f.Path,
			Message:  f.Message,
		})
	}
	return Event{
		Event:       "wiretwin.diff",
		Status:      status,
		Title:       title,
		Session:     res.SessionName,
		TargetA:     res.TargetA,
		TargetB:     res.TargetB,
		HealthScore: res.Summary.HealthScore,
		Regressions: res.Summary.Regressions,
		Breaking:    res.Summary.Breaking,
		NoiseMasked: res.Summary.NoiseMasked,
		TopFindings: top,
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
	}
}

func EventFromBaseline(chk trend.CheckResult) Event {
	status := "ok"
	title := fmt.Sprintf("WireTwin Baseline OK (streak %d/%d)", chk.Consecutive, chk.Window)
	if chk.Degraded {
		status = "regression"
		title = fmt.Sprintf("WireTwin Baseline DEGRADED (streak %d/%d)", chk.Consecutive, chk.Window)
	}
	return Event{
		Event:       "wiretwin.baseline",
		Status:      status,
		Title:       title,
		Regressions: chk.Consecutive,
		Details:     chk.Message,
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
	}
}

func ValidateWebhookURL(raw string, allowPrivate bool) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return nil, fmt.Errorf("invalid webhook URL: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("webhook URL scheme must be http or https, got %q", u.Scheme)
	}
	host := u.Hostname()
	if host == "" {
		return nil, errors.New("webhook URL missing host")
	}
	if ip := net.ParseIP(host); ip != nil {
		if err := validateIP(ip, allowPrivate); err != nil {
			return nil, err
		}
	}
	return u, nil
}

func validateIP(ip net.IP, allowPrivate bool) error {
	if ip == nil {
		return errors.New("invalid IP address")
	}
	if ip.IsUnspecified() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() {
		return fmt.Errorf("webhook target IP %s is blocked (link-local/metadata/unspecified)", ip.String())
	}
	if !allowPrivate && (ip.IsLoopback() || ip.IsPrivate()) {
		return fmt.Errorf("webhook target IP %s is private/loopback (pass --allow-private-webhook to allow)", ip.String())
	}
	return nil
}

func FormatPayload(ev Event, format, webhookURL string) ([]byte, error) {
	f := strings.ToLower(strings.TrimSpace(format))
	if f == "" {
		if strings.Contains(strings.ToLower(webhookURL), "hooks.slack.com") {
			f = "slack"
		} else {
			f = "json"
		}
	}
	switch f {
	case "json":
		return json.Marshal(ev)
	case "slack":
		emoji := ":white_check_mark:"
		if ev.Status == "regression" {
			emoji = ":rotating_light:"
		}
		var lines []string
		lines = append(lines, fmt.Sprintf("%s *%s*", emoji, ev.Title))
		if ev.TargetA != "" || ev.TargetB != "" {
			lines = append(lines, fmt.Sprintf("Targets: `%s` → `%s`", ev.TargetA, ev.TargetB))
		}
		if ev.Details != "" {
			lines = append(lines, ev.Details)
		} else {
			lines = append(lines, fmt.Sprintf("Health: *%d/100* · Regressions: *%d* (breaking: %d) · Noise masked: %d",
				ev.HealthScore, ev.Regressions, ev.Breaking, ev.NoiseMasked))
		}
		for _, fn := range ev.TopFindings {
			lines = append(lines, fmt.Sprintf("• `[%s]` `%s` — %s", fn.Category, fn.Path, fn.Message))
		}
		text := strings.Join(lines, "\n")
		payload := map[string]any{
			"text": text,
			"blocks": []map[string]any{
				{
					"type": "section",
					"text": map[string]any{"type": "mrkdwn", "text": text},
				},
			},
		}
		return json.Marshal(payload)
	default:
		return nil, fmt.Errorf("unsupported webhook format %q (want json or slack)", format)
	}
}

// Send delivers ev to the configured webhook URL with connection-time IP validation.
func Send(ctx context.Context, opts Options, ev Event) error {
	u, err := ValidateWebhookURL(opts.URL, opts.AllowPrivate)
	if err != nil {
		return err
	}
	payload, err := FormatPayload(ev, opts.Format, u.String())
	if err != nil {
		return err
	}
	timeout := opts.Timeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	dialer := &net.Dialer{Timeout: timeout}
	tr := &http.Transport{
		DialContext: func(dctx context.Context, network, addr string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(addr)
			if err != nil {
				return nil, err
			}
			ips, err := net.DefaultResolver.LookupIPAddr(dctx, host)
			if err != nil {
				return nil, err
			}
			for _, ipAddr := range ips {
				if err := validateIP(ipAddr.IP, opts.AllowPrivate); err != nil {
					return nil, err
				}
			}
			if len(ips) == 0 {
				return nil, errors.New("webhook host resolved to no IPs")
			}
			return dialer.DialContext(dctx, network, net.JoinHostPort(ips[0].IP.String(), port))
		},
	}
	defer tr.CloseIdleConnections()
	client := &http.Client{
		Transport: tr,
		Timeout:   timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), bytes.NewReader(payload))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "WireTwin-Webhook/1.0")
		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		resp.Body.Close()
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return nil
		}
		lastErr = fmt.Errorf("webhook returned HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
		if resp.StatusCode < 500 {
			return lastErr
		}
	}
	return lastErr
}
