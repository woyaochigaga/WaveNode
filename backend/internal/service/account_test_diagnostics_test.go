//go:build unit

package service

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestAccountDiagnosticsAdminOnlyAndRedacted(t *testing.T) {
	for _, admin := range []bool{false, true} {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest("POST", "/test?diagnostics=true", nil)
		c.Request.Header.Set("X-Admin-UI-Request", "1")
		if admin {
			EnableAccountTestDiagnostics(c)
		}
		s := &AccountTestService{}
		trace := s.beginTestTrace(c, "gpt-future-custom")
		trace.account = &Account{ID: 42, Name: "private-upstream", Platform: PlatformOpenAI}
		s.sendEvent(c, TestEvent{Type: "test_start", Model: "gpt-mapped-model"})
		_ = s.sendErrorAndEnd(c, `API returned 429: {"api_key":"diagnostic-secret"}`)
		body := w.Body.String()
		require.NotContains(t, body, "diagnostic-secret")
		if admin {
			require.Contains(t, body, `"type":"diagnostic"`)
			require.Contains(t, body, "private-upstream")
			require.Contains(t, body, trace.requestID)
			require.Contains(t, body, `"upstream_model":"gpt-mapped-model"`)
		} else {
			require.NotContains(t, body, "private-upstream")
			require.NotContains(t, body, `"type":"diagnostic"`)
			require.NotContains(t, body, `"account_id"`)
		}
	}
}

func TestGroupTestFutureModelsKeepPlatformIsolation(t *testing.T) {
	openai := &Account{Platform: PlatformOpenAI, Status: StatusActive, Schedulable: true, Type: AccountTypeOAuth}
	claude := &Account{Platform: PlatformAnthropic, Status: StatusActive, Schedulable: true}
	require.True(t, groupTestAccountSupportsModel(PlatformComposite, openai, "gpt-future-custom"))
	require.False(t, groupTestAccountSupportsModel(PlatformComposite, claude, "gpt-future-custom"))
	require.False(t, groupTestAccountSupportsModel(PlatformComposite, openai, "gpt-image-future"))
	openai.Credentials = map[string]any{"model_mapping": map[string]any{"allowed": "gpt-future-custom"}}
	require.False(t, groupTestAccountSupportsModel(PlatformComposite, openai, "gpt-future-custom"))
	require.True(t, groupTestAccountSupportsModel(PlatformComposite, openai, "allowed"))
}
