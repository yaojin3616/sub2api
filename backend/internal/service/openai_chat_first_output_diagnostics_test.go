//go:build unit

package service

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestChatFirstOutputDiagnostics(t *testing.T) {
	gin.SetMode(gin.TestMode)
	core, logs := observer.New(zap.InfoLevel)
	ctx := logger.IntoContext(context.Background(), zap.New(core))
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil).WithContext(ctx)
	body := strings.Join([]string{
		`data: {"type":"response.created","response":{"id":"r1"}}`, "",
		`data: {"type":"response.output_text.delta","delta":"private output"}`, "",
		`data: {"type":"response.completed","response":{"id":"r1","status":"completed"}}`, "",
	}, "\n")
	resp := &http.Response{Header: http.Header{"X-Request-Id": []string{"upstream-id"}}, Body: io.NopCloser(strings.NewReader(body))}
	svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig()}
	_, err := svc.handleChatStreamingResponse(resp, c, rawChatCompletionsTestAccount(), "test-model", "test-model", "test-model", time.Now(), openAISilentRefusalMinRequestBodyBytes)
	require.NoError(t, err)
	entries := logs.FilterMessage("openai chat_completions stream: first output diagnostics").All()
	require.Len(t, entries, 1)
	fields := entries[0].ContextMap()
	require.Equal(t, "response.created", fields["first_event_type"])
	require.Equal(t, "response.output_text.delta", fields["first_release_signal_type"])
	require.Equal(t, "response.created", fields["first_converted_chunk_event_type"])
	require.Equal(t, "pending_chunk", fields["first_write_kind"])
	require.Equal(t, int64(1), fields["pending_chunks_at_first_write"])
	require.GreaterOrEqual(t, fields["first_flush_ms"].(int64), int64(0))
	require.NotContains(t, entries[0].Message, "private output")
	require.NotContains(t, fields, "payload")
}

func TestChatFirstOutputDiagnosticsCanceledBeforeOutput(t *testing.T) {
	gin.SetMode(gin.TestMode)
	core, logs := observer.New(zap.InfoLevel)
	ctx, cancel := context.WithCancel(logger.IntoContext(context.Background(), zap.New(core)))
	cancel()
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/chat/completions", nil).WithContext(ctx)
	resp := &http.Response{Header: http.Header{}, Body: io.NopCloser(strings.NewReader(""))}
	svc := &OpenAIGatewayService{cfg: rawChatCompletionsTestConfig()}
	_, err := svc.handleChatStreamingResponse(resp, c, rawChatCompletionsTestAccount(), "test-model", "test-model", "test-model", time.Now(), openAISilentRefusalMinRequestBodyBytes)
	require.Error(t, err)
	entries := logs.FilterMessage("openai chat_completions stream: first output diagnostics").All()
	require.Len(t, entries, 1)
	fields := entries[0].ContextMap()
	require.Equal(t, true, fields["downstream_context_canceled"])
	require.Equal(t, int64(-1), fields["first_write_attempt_ms"])
}
