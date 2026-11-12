package service

import (
	"regexp"
	"strings"

	"github.com/tidwall/gjson"
)

var opsRateLimitPatterns = []struct {
	kind    string
	pattern *regexp.Regexp
}{
	{"concurrency", regexp.MustCompile(`(?i)(^|[^a-z])(concurrency|concurrent)([^a-z]|$)|too many pending requests|并发`)},
	{"tpm", regexp.MustCompile(`(?i)(^|[^a-z])tpm([^a-z]|$)|tokens?[_ -]per[_ -]min(ute)?|tokens?\s*/\s*min(ute)?|令牌.{0,8}每分钟`)},
	{"rpm", regexp.MustCompile(`(?i)(^|[^a-z])rpm([^a-z]|$)|requests?[_ -]per[_ -]min(ute)?|requests?\s*/\s*min(ute)?`)},
	{"quota", regexp.MustCompile(`(?i)\b(quota|insufficient_quota)\b|额度|配额|限额`)},
}

// Only inspect error diagnostics, never request payloads or earlier retry events.
// An upstream 429 alone cannot prove whether concurrency, TPM or RPM caused it.
func opsRateLimitText(text string) string {
	if gjson.Valid(text) {
		var fields []string
		for _, path := range []string{"error.code", "error.type", "error.message", "error.status", "code", "type", "message"} {
			if v := gjson.Get(text, path); v.Type == gjson.String {
				fields = append(fields, v.String())
			}
		}
		text = strings.Join(fields, " ")
	}
	return text
}

func opsRateLimitKind(text string) string {
	var kind string
	for _, p := range opsRateLimitPatterns {
		if p.pattern.MatchString(text) {
			if kind != "" {
				// Conflicting dimensions need operator inspection.
				return "unknown"
			}
			kind = p.kind
		}
	}
	if kind == "" {
		return "unknown"
	}
	return kind
}

func enrichOpsRateLimit(d *OpsErrorLogDetail) {
	if d == nil {
		return
	}
	if d.StatusCode != 429 && (d.UpstreamStatusCode == nil || *d.UpstreamStatusCode != 429) && d.Type != "rate_limit_error" && d.Phase != "concurrency" {
		return
	}
	d.RateLimitSource, d.RateLimitType = "unknown", "unknown"
	code := strings.ToLower(gjson.Get(d.ErrorBody, "error.code").String())
	if code == "" {
		code = strings.ToLower(gjson.Get(d.ErrorBody, "code").String())
	}
	// Explicit local failures take precedence over stale upstream retry context.
	switch code {
	case "gateway_concurrency_limit", "gateway_queue_full":
		d.RateLimitSource, d.RateLimitType = "local", "concurrency"
		return
	case "group_rpm_exceeded", "user_rpm_exceeded":
		d.RateLimitSource, d.RateLimitType = "local", "rpm"
		return
	case "api_key_quota_exhausted", "user_platform_daily_quota_exhausted", "user_platform_weekly_quota_exhausted", "user_platform_monthly_quota_exhausted":
		d.RateLimitSource, d.RateLimitType = "local", "quota"
		return
	}
	if d.Phase == "concurrency" {
		d.RateLimitSource, d.RateLimitType = "local", "concurrency"
		return
	}
	if d.IsBusinessLimited {
		d.RateLimitSource = "local"
	} else if d.Source == "upstream_http" || d.Owner == "provider" || (d.UpstreamStatusCode != nil && *d.UpstreamStatusCode == 429) {
		d.RateLimitSource = "upstream"
	} else if d.Source == "gateway" || d.Source == "client_request" {
		d.RateLimitSource = "local"
	}
	if d.RateLimitSource == "upstream" {
		// Prefer the final provider response over the gateway's generic wrapper.
		text := strings.TrimSpace(opsRateLimitText(d.UpstreamErrorDetail) + " " + opsRateLimitText(d.UpstreamErrorMessage))
		if text != "" {
			d.RateLimitType = opsRateLimitKind(text)
			return
		}
	}
	d.RateLimitType = opsRateLimitKind(opsRateLimitText(d.ErrorBody) + " " + d.Message)
}
