//go:build unit

package handler

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/repository"
	servermiddleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestCanvasAuthorizationCodeAndSession(t *testing.T) {
	gin.SetMode(gin.TestMode)
	redisServer := miniredis.RunT(t)
	redisClient := redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	t.Cleanup(func() { _ = redisClient.Close() })
	user := &service.User{ID: 17, Email: "user@example.test", Username: "canvas-user", Role: service.RoleUser, Status: service.StatusActive}
	repo := &userHandlerRepoStub{user: user}
	cfg := &config.Config{CanvasOrigin: "https://canvas.example.test"}
	cfg.JWT.Secret = "test-secret"
	cfg.JWT.ExpireHour = 1
	cfg.JWT.RefreshTokenExpireDays = 30
	authService := service.NewAuthService(nil, repo, nil, repository.NewRefreshTokenCache(redisClient), cfg, nil, nil, nil, nil, nil, nil, nil, nil)
	userService := service.NewUserService(repo, nil, nil, nil)
	bridge := NewCanvasAuthHandler(&AuthHandler{cfg: cfg, authService: authService, userService: userService}, redisClient)
	pair, err := authService.GenerateTokenPair(context.Background(), user, "family-17")
	require.NoError(t, err)
	require.NotEmpty(t, pair.RefreshToken)

	verifier := "test-verifier-with-enough-entropy-for-the-pkce-flow"
	hash := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(hash[:])
	callback := cfg.CanvasOrigin + "/auth/callback"
	call := func(method, path string, body any, origin string, cookie *http.Cookie, handler gin.HandlerFunc) *httptest.ResponseRecorder {
		t.Helper()
		payload, err := json.Marshal(body)
		require.NoError(t, err)
		recorder := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(recorder)
		c.Request = httptest.NewRequest(method, path, bytes.NewReader(payload))
		c.Request.Header.Set("Content-Type", "application/json")
		if origin != "" {
			c.Request.Header.Set("Origin", origin)
		}
		if cookie != nil {
			c.Request.AddCookie(cookie)
		}
		c.Set(string(servermiddleware.ContextKeyUser), servermiddleware.AuthSubject{UserID: user.ID})
		c.Set(servermiddleware.ContextKeySessionID, "family-17")
		handler(c)
		return recorder
	}

	state := "random-state-with-enough-entropy"
	badRedirect := call(http.MethodPost, "/api/v1/auth/canvas/authorize", canvasAuthorizeRequest{RedirectURI: "https://evil.example/callback", Challenge: challenge, State: state}, "", nil, bridge.Authorize)
	require.Equal(t, http.StatusBadRequest, badRedirect.Code)
	issued := call(http.MethodPost, "/api/v1/auth/canvas/authorize", canvasAuthorizeRequest{RedirectURI: callback, Challenge: challenge, State: state}, "", nil, bridge.Authorize)
	require.Equal(t, http.StatusOK, issued.Code)
	var issuedBody struct {
		Data struct {
			Code string `json:"code"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(issued.Body.Bytes(), &issuedBody))
	require.NotEmpty(t, issuedBody.Data.Code)
	wrongPKCE := call(http.MethodPost, "/api/v1/canvas/session", canvasExchangeRequest{Code: issuedBody.Data.Code, Verifier: "another-verifier-with-enough-entropy-for-pkce-flow", RedirectURI: callback}, cfg.CanvasOrigin, nil, bridge.Exchange)
	require.Equal(t, http.StatusUnauthorized, wrongPKCE.Code)
	usedCode := call(http.MethodPost, "/api/v1/canvas/session", canvasExchangeRequest{Code: issuedBody.Data.Code, Verifier: verifier, RedirectURI: callback}, cfg.CanvasOrigin, nil, bridge.Exchange)
	require.Equal(t, http.StatusUnauthorized, usedCode.Code)
	issued = call(http.MethodPost, "/api/v1/auth/canvas/authorize", canvasAuthorizeRequest{RedirectURI: callback, Challenge: challenge, State: state}, "", nil, bridge.Authorize)
	require.Equal(t, http.StatusOK, issued.Code)
	require.NoError(t, json.Unmarshal(issued.Body.Bytes(), &issuedBody))

	wrongOrigin := call(http.MethodPost, "/api/v1/canvas/session", canvasExchangeRequest{Code: issuedBody.Data.Code, Verifier: verifier, RedirectURI: callback}, "https://evil.example", nil, bridge.Exchange)
	require.Equal(t, http.StatusForbidden, wrongOrigin.Code)
	exchanged := call(http.MethodPost, "/api/v1/canvas/session", canvasExchangeRequest{Code: issuedBody.Data.Code, Verifier: verifier, RedirectURI: callback}, cfg.CanvasOrigin, nil, bridge.Exchange)
	require.Equal(t, http.StatusOK, exchanged.Code)
	cookies := exchanged.Result().Cookies()
	require.Len(t, cookies, 1)
	require.Equal(t, canvasCookiePath, cookies[0].Path)
	require.True(t, cookies[0].HttpOnly)
	require.True(t, cookies[0].Secure)
	require.NotContains(t, cookies[0].Value, "rt_")
	require.NotContains(t, exchanged.Body.String(), pair.AccessToken)
	replayed := call(http.MethodPost, "/api/v1/canvas/session", canvasExchangeRequest{Code: issuedBody.Data.Code, Verifier: verifier, RedirectURI: callback}, cfg.CanvasOrigin, nil, bridge.Exchange)
	require.Equal(t, http.StatusUnauthorized, replayed.Code)
	current := call(http.MethodGet, "/api/v1/canvas/session", nil, "", cookies[0], bridge.Session)
	require.Equal(t, http.StatusOK, current.Code)
	require.Contains(t, current.Body.String(), "canvas-user")
	require.NotContains(t, current.Body.String(), "refresh_token")
	wrongWriteOrigin := call(http.MethodPut, "/api/v1/canvas/sync/canvas", canvasManifestWrite{Version: 0, Data: json.RawMessage(`{"projects":[]}`)}, "https://evil.example", cookies[0], bridge.PutManifest)
	require.Equal(t, http.StatusForbidden, wrongWriteOrigin.Code)
	issued = call(http.MethodPost, "/api/v1/auth/canvas/authorize", canvasAuthorizeRequest{RedirectURI: callback, Challenge: challenge, State: state}, "", nil, bridge.Authorize)
	require.Equal(t, http.StatusOK, issued.Code)
	require.NoError(t, json.Unmarshal(issued.Body.Bytes(), &issuedBody))
	redisServer.FastForward(canvasCodeTTL + time.Second)
	expiredCode := call(http.MethodPost, "/api/v1/canvas/session", canvasExchangeRequest{Code: issuedBody.Data.Code, Verifier: verifier, RedirectURI: callback}, cfg.CanvasOrigin, nil, bridge.Exchange)
	require.Equal(t, http.StatusUnauthorized, expiredCode.Code)
	require.NoError(t, authService.RevokeSessionByRefreshToken(context.Background(), pair.RefreshToken))
	expired := call(http.MethodGet, "/api/v1/canvas/session", nil, "", cookies[0], bridge.Session)
	require.Equal(t, http.StatusUnauthorized, expired.Code)

	loggedOut := call(http.MethodDelete, "/api/v1/canvas/session", nil, cfg.CanvasOrigin, cookies[0], bridge.Logout)
	require.Equal(t, http.StatusOK, loggedOut.Code)
}

func TestCanvasGatewayPathWhitelist(t *testing.T) {
	require.True(t, allowedCanvasGatewayPath(http.MethodPost, "/v1/chat/completions"))
	require.True(t, allowedCanvasGatewayPath(http.MethodPost, "/v1/responses"))
	require.True(t, allowedCanvasGatewayPath(http.MethodPost, "/v1/images/generations"))
	require.True(t, allowedCanvasGatewayPath(http.MethodPost, "/v1/images/edits"))
	require.True(t, allowedCanvasGatewayPath(http.MethodPost, "/v1/videos"))
	require.True(t, allowedCanvasGatewayPath(http.MethodPost, "/v1/tts"))
	require.False(t, allowedCanvasGatewayPath(http.MethodPost, "/v1/audio/speech"))
	require.True(t, allowedCanvasGatewayPath(http.MethodGet, "/v1/videos/task-1"))
	require.True(t, allowedCanvasGatewayPath(http.MethodGet, "/v1/videos/task-1/content"))
	require.False(t, allowedCanvasGatewayPath(http.MethodGet, "/api/v1/keys"))
	require.False(t, allowedCanvasGatewayPath(http.MethodPost, "/api/v1/canvas/gateway/1/v1/models"))
	require.False(t, allowedCanvasGatewayPath(http.MethodDelete, "/v1/models"))
}

func TestCanvasSessionBindingRequiresBothFingerprints(t *testing.T) {
	binding := &service.SessionBinding{IP: "192.0.2.10", UserAgent: "canvas-test"}
	require.True(t, validCanvasSessionBinding(binding.Hash(), binding))
	require.False(t, validCanvasSessionBinding("", binding))
	require.False(t, validCanvasSessionBinding(binding.Hash(), nil))
	require.False(t, validCanvasSessionBinding(binding.Hash(), &service.SessionBinding{IP: "192.0.2.11", UserAgent: "canvas-test"}))
}

type canvasBindingSettingRepoStub struct{ service.SettingRepository }

func (canvasBindingSettingRepoStub) GetValue(_ context.Context, _ string) (string, error) {
	return "true", nil
}

func TestCanvasSessionRejectsMissingRequestBinding(t *testing.T) {
	gin.SetMode(gin.TestMode)
	redisServer := miniredis.RunT(t)
	redisClient := redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	t.Cleanup(func() { _ = redisClient.Close() })
	user := &service.User{ID: 17, Role: service.RoleUser, Status: service.StatusActive}
	userRepo := &userHandlerRepoStub{user: user}
	cfg := &config.Config{CanvasOrigin: "https://canvas.example.test"}
	cfg.JWT.Secret = "test-secret"
	cfg.JWT.ExpireHour = 1
	cfg.JWT.RefreshTokenExpireDays = 30
	authService := service.NewAuthService(nil, userRepo, nil, repository.NewRefreshTokenCache(redisClient), cfg, nil, nil, nil, nil, nil, nil, nil, nil)
	_, err := authService.GenerateTokenPair(context.Background(), user, "family-17")
	require.NoError(t, err)
	bridge := NewCanvasAuthHandler(&AuthHandler{
		cfg: cfg, authService: authService, userService: service.NewUserService(userRepo, nil, nil, nil),
		settingSvc: service.NewSettingService(canvasBindingSettingRepoStub{}, cfg),
	}, redisClient)
	binding := &service.SessionBinding{IP: "192.0.2.10", UserAgent: "canvas-test"}
	token, err := randomCanvasCode()
	require.NoError(t, err)
	loadedUser, err := bridge.auth.userService.GetByID(context.Background(), user.ID)
	require.NoError(t, err)
	record, err := json.Marshal(canvasSessionRecord{UserID: user.ID, TokenVersion: loadedUser.TokenVersion, FamilyID: "family-17", BindingHash: binding.Hash()})
	require.NoError(t, err)
	require.NoError(t, redisClient.Set(context.Background(), canvasSessionKey(token), record, time.Hour).Err())

	boundContext, _ := gin.CreateTestContext(httptest.NewRecorder())
	boundContext.Request = httptest.NewRequest(http.MethodGet, "/api/v1/canvas/session", nil)
	boundContext.Request = boundContext.Request.WithContext(service.WithSessionBinding(boundContext.Request.Context(), binding))
	_, err = bridge.readSession(boundContext, token)
	require.NoError(t, err)

	unboundContext, _ := gin.CreateTestContext(httptest.NewRecorder())
	unboundContext.Request = httptest.NewRequest(http.MethodGet, "/api/v1/canvas/session", nil)
	_, err = bridge.readSession(unboundContext, token)
	require.ErrorContains(t, err, "binding mismatch")
	active, err := authService.HasActiveRefreshFamily(context.Background(), user.ID, "family-17")
	require.NoError(t, err)
	require.False(t, active)
}

type canvasKeyRepoStub struct {
	service.APIKeyRepository
	key *service.APIKey
}

func (r *canvasKeyRepoStub) GetByID(_ context.Context, _ int64) (*service.APIKey, error) {
	return r.key, nil
}

func (r *canvasKeyRepoStub) ListByUserID(_ context.Context, _ int64, _ pagination.PaginationParams, _ service.APIKeyListFilters) ([]service.APIKey, *pagination.PaginationResult, error) {
	return []service.APIKey{*r.key}, &pagination.PaginationResult{Total: 1}, nil
}

type canvasSyncRepoStub struct{ service.CanvasSyncRepository }

func TestCanvasGatewayKeyIsolationAndForwarding(t *testing.T) {
	gin.SetMode(gin.TestMode)
	redisServer := miniredis.RunT(t)
	redisClient := redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	t.Cleanup(func() { _ = redisClient.Close() })
	user := &service.User{ID: 17, Role: service.RoleUser, Status: service.StatusActive}
	userRepo := &userHandlerRepoStub{user: user}
	cfg := &config.Config{CanvasOrigin: "https://canvas.example.test"}
	cfg.JWT.Secret = "test-secret"
	cfg.JWT.ExpireHour = 1
	cfg.JWT.RefreshTokenExpireDays = 30
	authService := service.NewAuthService(nil, userRepo, nil, repository.NewRefreshTokenCache(redisClient), cfg, nil, nil, nil, nil, nil, nil, nil, nil)
	_, err := authService.GenerateTokenPair(context.Background(), user, "family-17")
	require.NoError(t, err)
	userService := service.NewUserService(userRepo, nil, nil, nil)
	loadedUser, err := userService.GetByID(context.Background(), user.ID)
	require.NoError(t, err)
	key := &service.APIKey{ID: 3, UserID: 99, Key: "test-secret-key", Name: "my-key", Status: service.StatusAPIKeyActive}
	bridge := NewCanvasAuthHandler(&AuthHandler{
		cfg: cfg, authService: authService, userService: userService,
		canvasSyncRepo: &canvasSyncRepoStub{}, canvasKeyService: service.NewAPIKeyService(&canvasKeyRepoStub{key: key}, nil, nil, nil, nil, nil, cfg),
	}, redisClient)
	token, err := randomCanvasCode()
	require.NoError(t, err)
	encoded, err := json.Marshal(canvasSessionRecord{UserID: user.ID, TokenVersion: loadedUser.TokenVersion, FamilyID: "family-17"})
	require.NoError(t, err)
	require.NoError(t, redisClient.Set(context.Background(), canvasSessionKey(token), encoded, time.Hour).Err())
	testContext, _ := gin.CreateTestContext(httptest.NewRecorder())
	testContext.Request = httptest.NewRequest(http.MethodGet, "/api/v1/canvas/session", nil)
	_, err = bridge.readSession(testContext, token)
	require.NoError(t, err)
	router := gin.New()
	reachedGateway := false
	router.GET("/v1/models", func(c *gin.Context) {
		reachedGateway = true
		require.Equal(t, "Bearer test-secret-key", c.GetHeader("Authorization"))
		require.Empty(t, c.GetHeader("Cookie"))
		c.Status(http.StatusOK)
	})
	router.POST("/v1/responses", func(c *gin.Context) {
		// 网关必须改用当前账号的 Key，同时保留生成请求体和 SSE 响应。
		require.Equal(t, "Bearer test-secret-key", c.GetHeader("Authorization"))
		require.Empty(t, c.GetHeader("Cookie"))
		require.Empty(t, c.GetHeader("X-API-Key"))
		require.Empty(t, c.Query("key"))
		require.Empty(t, c.Query("api_key"))
		require.Equal(t, "1", c.Query("trace"))
		body, err := io.ReadAll(c.Request.Body)
		require.NoError(t, err)
		require.JSONEq(t, `{"model":"gpt-test","stream":true}`, string(body))
		c.Data(http.StatusOK, "text/event-stream", []byte("data: {\"ok\":true}\n\n"))
	})
	router.Any("/api/v1/canvas/gateway/:keyID/*path", bridge.Gateway(router))
	router.GET("/api/v1/canvas/keys", bridge.ListKeys)
	router.GET("/api/v1/canvas/sync/:domain", bridge.GetManifest)
	router.PUT("/api/v1/canvas/sync/files/:storageKey", bridge.UploadFile)
	request := func() *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/canvas/gateway/3/v1/models", nil)
		req.AddCookie(&http.Cookie{Name: canvasCookieName, Value: token})
		router.ServeHTTP(recorder, req)
		return recorder
	}

	require.Equal(t, http.StatusNotFound, request().Code)
	require.False(t, reachedGateway)
	key.UserID = user.ID
	key.Status = service.StatusAPIKeyDisabled
	require.Equal(t, http.StatusForbidden, request().Code)
	require.False(t, reachedGateway)
	key.Status = service.StatusAPIKeyActive
	expiredAt := time.Now().Add(-time.Minute)
	key.ExpiresAt = &expiredAt
	require.Equal(t, http.StatusForbidden, request().Code)
	require.False(t, reachedGateway)
	key.ExpiresAt = nil
	key.Quota = 1
	key.QuotaUsed = 1
	require.Equal(t, http.StatusForbidden, request().Code)
	require.False(t, reachedGateway)
	key.QuotaUsed = 0
	require.Equal(t, http.StatusOK, request().Code)
	require.True(t, reachedGateway)
	listResponse := httptest.NewRecorder()
	listRequest := httptest.NewRequest(http.MethodGet, "/api/v1/canvas/keys", nil)
	listRequest.Header.Set("X-Canvas-Account-ID", "17")
	listRequest.AddCookie(&http.Cookie{Name: canvasCookieName, Value: token})
	router.ServeHTTP(listResponse, listRequest)
	require.Equal(t, http.StatusOK, listResponse.Code)
	require.Contains(t, listResponse.Body.String(), "my-key")
	require.NotContains(t, listResponse.Body.String(), key.Key)
	// 同一请求在不同分组下必须以实际路由权限为准。
	router.POST("/v1/videos", func(c *gin.Context) { c.Status(http.StatusAccepted) })
	for _, tc := range []struct {
		platform string
		status   int
	}{
		{service.PlatformOpenAI, http.StatusForbidden},
		{service.PlatformGrok, http.StatusAccepted},
		{service.PlatformComposite, http.StatusAccepted},
	} {
		key.Group = &service.Group{Platform: tc.platform, Status: service.StatusActive}
		req := httptest.NewRequest(http.MethodPost, "/api/v1/canvas/gateway/3/v1/videos", nil)
		req.Header.Set("Origin", cfg.CanvasOrigin)
		req.AddCookie(&http.Cookie{Name: canvasCookieName, Value: token})
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		require.Equal(t, tc.status, res.Code, tc.platform)
	}
	key.Group = nil
	// 旧标签的账号 ID 与新 Cookie 不一致时，清单和 Key 都必须在读取前拒绝。
	for _, path := range []string{"/api/v1/canvas/keys", "/api/v1/canvas/sync/canvas"} {
		mismatch := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("X-Canvas-Account-ID", "18")
		req.AddCookie(&http.Cookie{Name: canvasCookieName, Value: token})
		router.ServeHTTP(mismatch, req)
		require.Equal(t, http.StatusForbidden, mismatch.Code)
	}
	oversized := httptest.NewRecorder()
	oversizedRequest := httptest.NewRequest(http.MethodPut, "/api/v1/canvas/sync/files/image:large", nil)
	oversizedRequest.ContentLength = service.CanvasFileMaxBytes + 1
	oversizedRequest.Header.Set("Origin", cfg.CanvasOrigin)
	oversizedRequest.Header.Set("X-Canvas-Account-ID", "17")
	oversizedRequest.AddCookie(&http.Cookie{Name: canvasCookieName, Value: token})
	router.ServeHTTP(oversized, oversizedRequest)
	require.Equal(t, http.StatusRequestEntityTooLarge, oversized.Code)
	streamResponse := httptest.NewRecorder()
	streamRequest := httptest.NewRequest(http.MethodPost, "/api/v1/canvas/gateway/3/v1/responses?key=ignored&api_key=ignored&trace=1", bytes.NewBufferString(`{"model":"gpt-test","stream":true}`))
	streamRequest.Header.Set("Origin", cfg.CanvasOrigin)
	streamRequest.Header.Set("Authorization", "Bearer caller-key")
	streamRequest.Header.Set("X-API-Key", "caller-key")
	streamRequest.AddCookie(&http.Cookie{Name: canvasCookieName, Value: token})
	badOriginRequest := streamRequest.Clone(context.Background())
	badOriginRequest.Header.Set("Origin", "https://other.example.test")
	badOriginResponse := httptest.NewRecorder()
	router.ServeHTTP(badOriginResponse, badOriginRequest)
	require.Equal(t, http.StatusForbidden, badOriginResponse.Code)
	router.ServeHTTP(streamResponse, streamRequest)
	require.Equal(t, http.StatusOK, streamResponse.Code)
	require.Contains(t, streamResponse.Header().Get("Content-Type"), "text/event-stream")
	require.Equal(t, "data: {\"ok\":true}\n\n", streamResponse.Body.String())
}
