package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOpsRateLimitAttribution(t *testing.T) {
	upstream429 := 429
	for _, tt := range []struct {
		name         string
		d            OpsErrorLogDetail
		source, kind string
	}{
		{"local concurrency after upstream TPM", OpsErrorLogDetail{OpsErrorLog: OpsErrorLog{StatusCode: 429}, ErrorBody: `{"error":{"code":"gateway_concurrency_limit"}}`, UpstreamStatusCode: &upstream429, UpstreamErrorDetail: `{"error":{"message":"tokens per minute exceeded"}}`}, "local", "concurrency"},
		{"queue full", OpsErrorLogDetail{OpsErrorLog: OpsErrorLog{StatusCode: 429}, ErrorBody: `{"error":{"code":"gateway_queue_full"}}`}, "local", "concurrency"},
		{"local RPM", OpsErrorLogDetail{OpsErrorLog: OpsErrorLog{StatusCode: 429}, ErrorBody: `{"error":{"code":"GROUP_RPM_EXCEEDED"}}`}, "local", "rpm"},
		{"actual local RPM response", OpsErrorLogDetail{OpsErrorLog: OpsErrorLog{StatusCode: 429, Source: "upstream_http", Owner: "provider"}, IsBusinessLimited: true, ErrorBody: `{"error":{"type":"rate_limit_exceeded","message":"group requests-per-minute limit exceeded"}}`}, "local", "rpm"},
		{"actual local key spend limit", OpsErrorLogDetail{OpsErrorLog: OpsErrorLog{StatusCode: 429, Message: "api key 5小时限额已用完"}, IsBusinessLimited: true}, "local", "quota"},
		{"local quota", OpsErrorLogDetail{OpsErrorLog: OpsErrorLog{StatusCode: 429}, ErrorBody: `{"code":"API_KEY_QUOTA_EXHAUSTED"}`}, "local", "quota"},
		{"upstream TPM behind 502", OpsErrorLogDetail{OpsErrorLog: OpsErrorLog{StatusCode: 502, Owner: "provider"}, UpstreamStatusCode: &upstream429, UpstreamErrorDetail: `{"error":{"message":"Rate limit reached on tokens per min (TPM)"}}`}, "upstream", "tpm"},
		{"upstream concurrency", OpsErrorLogDetail{OpsErrorLog: OpsErrorLog{StatusCode: 429, Source: "upstream_http"}, UpstreamErrorMessage: "Concurrent request limit exceeded"}, "upstream", "concurrency"},
		{"upstream RPM", OpsErrorLogDetail{OpsErrorLog: OpsErrorLog{StatusCode: 429, Source: "upstream_http"}, UpstreamErrorMessage: "requests per minute exceeded"}, "upstream", "rpm"},
		{"generic upstream 429", OpsErrorLogDetail{OpsErrorLog: OpsErrorLog{StatusCode: 429, Owner: "provider"}, UpstreamErrorMessage: "Too many requests"}, "upstream", "unknown"},
		{"ignore previous attempt TPM", OpsErrorLogDetail{OpsErrorLog: OpsErrorLog{StatusCode: 429, Owner: "provider"}, UpstreamErrorMessage: "Too many requests", UpstreamErrors: `[{"message":"TPM exceeded"}]`}, "upstream", "unknown"},
		{"ignore echoed request", OpsErrorLogDetail{OpsErrorLog: OpsErrorLog{StatusCode: 429, Source: "upstream_http"}, UpstreamErrorDetail: `{"error":{"message":"Too many requests"},"request":{"text":"TPM concurrency"}}`}, "upstream", "unknown"},
		{"ambiguous dimensions", OpsErrorLogDetail{OpsErrorLog: OpsErrorLog{StatusCode: 429, Owner: "provider"}, UpstreamErrorMessage: "RPM or TPM limit exceeded"}, "upstream", "unknown"},
		{"legacy unknown source", OpsErrorLogDetail{OpsErrorLog: OpsErrorLog{StatusCode: 429, Message: "Too many requests"}}, "unknown", "unknown"},
		{"stream concurrency", OpsErrorLogDetail{OpsErrorLog: OpsErrorLog{StatusCode: 200, Phase: "concurrency", Type: "rate_limit_error"}}, "local", "concurrency"},
		{"non rate limit", OpsErrorLogDetail{OpsErrorLog: OpsErrorLog{StatusCode: 500}}, "", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			repo := &opsRepoMock{GetErrorLogByIDFn: func(context.Context, int64) (*OpsErrorLogDetail, error) { return &tt.d, nil }}
			svc := NewOpsService(repo, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil)
			d, err := svc.GetErrorLogByID(context.Background(), 1)
			require.NoError(t, err)
			require.Equal(t, tt.source, d.RateLimitSource)
			require.Equal(t, tt.kind, d.RateLimitType)
		})
	}
}
