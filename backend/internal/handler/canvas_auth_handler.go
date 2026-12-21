package handler

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	servermiddleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

const canvasCodeTTL = 5 * time.Minute
const canvasCookieName = "canvas_session"
const canvasCookiePath = "/api/canvas"

var canvasStorageKeyPattern = regexp.MustCompile(`^(image|video|audio|file|video-reference|audio-reference):[A-Za-z0-9_-]{1,120}$`)
var canvasVideoPathPattern = regexp.MustCompile(`^/v1/videos/[A-Za-z0-9_-]{1,128}(/content)?$`)

type canvasCodeRecord struct {
	UserID       int64  `json:"user_id"`
	TokenVersion int64  `json:"token_version"`
	FamilyID     string `json:"family_id"`
	Challenge    string `json:"challenge"`
	RedirectURI  string `json:"redirect_uri"`
}

type canvasSessionRecord struct {
	UserID       int64  `json:"user_id"`
	TokenVersion int64  `json:"token_version"`
	FamilyID     string `json:"family_id"`
	BindingHash  string `json:"binding_hash,omitempty"`
}

type canvasAuthorizeRequest struct {
	RedirectURI string `json:"redirect_uri"`
	Challenge   string `json:"code_challenge"`
	State       string `json:"state"`
}

type canvasExchangeRequest struct {
	Code        string `json:"code"`
	Verifier    string `json:"code_verifier"`
	RedirectURI string `json:"redirect_uri"`
}

// CanvasAuthHandler 将中转站登录会话换成只在画布接口发送的 HttpOnly Cookie。
type CanvasAuthHandler struct {
	auth  *AuthHandler
	redis *redis.Client
}

func NewCanvasAuthHandler(auth *AuthHandler, redisClient *redis.Client) *CanvasAuthHandler {
	return &CanvasAuthHandler{auth: auth, redis: redisClient}
}

func (h *CanvasAuthHandler) enabled() bool {
	return h.auth != nil && h.auth.cfg != nil && h.auth.cfg.CanvasOrigin != "" && h.redis != nil
}

func (h *CanvasAuthHandler) callbackURI() string {
	return h.auth.cfg.CanvasOrigin + "/auth/callback"
}

func canvasCodeKey(code string) string {
	hash := sha256.Sum256([]byte(code))
	return "canvas_auth_code:" + base64.RawURLEncoding.EncodeToString(hash[:])
}

func canvasSessionKey(token string) string {
	hash := sha256.Sum256([]byte(token))
	return "canvas_session:" + base64.RawURLEncoding.EncodeToString(hash[:])
}

func randomCanvasCode() (string, error) {
	data := make([]byte, 32)
	if _, err := rand.Read(data); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(data), nil
}

// Authorize 由已登录的中转站页面调用，授权码绑定用户、原登录会话和 PKCE 挑战。
func (h *CanvasAuthHandler) Authorize(c *gin.Context) {
	if !h.enabled() {
		response.NotFound(c, "Canvas login is not configured")
		return
	}
	var req canvasAuthorizeRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.RedirectURI != h.callbackURI() || len(req.State) < 16 || len(req.State) > 128 {
		response.BadRequest(c, "Invalid canvas authorization request")
		return
	}
	challenge, err := base64.RawURLEncoding.DecodeString(req.Challenge)
	if err != nil || len(challenge) != sha256.Size {
		response.BadRequest(c, "Invalid PKCE challenge")
		return
	}
	subject, ok := servermiddleware.GetAuthSubjectFromContext(c)
	familyID := c.GetString(servermiddleware.ContextKeySessionID)
	if !ok || familyID == "" {
		response.Unauthorized(c, "Login session is required")
		return
	}
	active, err := h.auth.authService.HasActiveRefreshFamily(c.Request.Context(), subject.UserID, familyID)
	if err != nil {
		response.InternalError(c, "Could not verify login session")
		return
	}
	if !active {
		response.Unauthorized(c, "Login session has expired")
		return
	}
	user, err := h.auth.userService.GetByID(c.Request.Context(), subject.UserID)
	if err != nil || user == nil || !user.IsActive() {
		response.InternalError(c, "Could not load user")
		return
	}
	code, err := randomCanvasCode()
	if err != nil {
		response.InternalError(c, "Could not create authorization code")
		return
	}
	record, err := json.Marshal(canvasCodeRecord{UserID: user.ID, TokenVersion: user.TokenVersion, FamilyID: familyID, Challenge: req.Challenge, RedirectURI: req.RedirectURI})
	if err != nil {
		response.InternalError(c, "Could not create authorization code")
		return
	}
	stored, err := h.redis.SetNX(c.Request.Context(), canvasCodeKey(code), record, canvasCodeTTL).Result()
	if err != nil || !stored {
		response.InternalError(c, "Could not store authorization code")
		return
	}
	response.Success(c, gin.H{"code": code, "state": req.State})
}

func (h *CanvasAuthHandler) validCanvasOrigin(c *gin.Context) bool {
	return h.enabled() && c.GetHeader("Origin") == h.auth.cfg.CanvasOrigin
}

// Exchange 一次性消费授权码；验证失败后不能再次使用该码。
func (h *CanvasAuthHandler) Exchange(c *gin.Context) {
	if !h.validCanvasOrigin(c) {
		response.Forbidden(c, "Canvas origin is not allowed")
		return
	}
	var req canvasExchangeRequest
	if err := c.ShouldBindJSON(&req); err != nil || len(req.Code) != 43 || len(req.Verifier) < 43 || len(req.Verifier) > 128 || req.RedirectURI != h.callbackURI() {
		response.BadRequest(c, "Invalid canvas session request")
		return
	}
	encoded, err := h.redis.GetDel(c.Request.Context(), canvasCodeKey(req.Code)).Result()
	if errors.Is(err, redis.Nil) {
		response.Unauthorized(c, "Authorization code is invalid or expired")
		return
	}
	if err != nil {
		response.InternalError(c, "Could not read authorization code")
		return
	}
	var record canvasCodeRecord
	if json.Unmarshal([]byte(encoded), &record) != nil || record.RedirectURI != req.RedirectURI {
		response.Unauthorized(c, "Authorization code is invalid")
		return
	}
	challenge := sha256.Sum256([]byte(req.Verifier))
	expected := base64.RawURLEncoding.EncodeToString(challenge[:])
	if subtle.ConstantTimeCompare([]byte(expected), []byte(record.Challenge)) != 1 {
		response.Unauthorized(c, "PKCE verification failed")
		return
	}
	active, err := h.auth.authService.HasActiveRefreshFamily(c.Request.Context(), record.UserID, record.FamilyID)
	if err != nil {
		response.InternalError(c, "Could not verify login session")
		return
	}
	if !active {
		response.Unauthorized(c, "Login session has expired")
		return
	}
	user, err := h.auth.userService.GetByID(c.Request.Context(), record.UserID)
	if err != nil || user == nil || !user.IsActive() || user.TokenVersion != record.TokenVersion {
		response.Unauthorized(c, "User session has expired")
		return
	}
	sessionToken, err := randomCanvasCode()
	if err != nil {
		response.InternalError(c, "Could not create canvas session")
		return
	}
	bindingHash := ""
	binding := service.SessionBindingFromContext(c.Request.Context())
	if binding != nil {
		bindingHash = binding.Hash()
	}
	if h.auth.settingSvc != nil && h.auth.settingSvc.IsSessionBindingEnabled(c.Request.Context()) && bindingHash == "" {
		response.Unauthorized(c, "Canvas session binding is required")
		return
	}
	sessionData, err := json.Marshal(canvasSessionRecord{UserID: user.ID, TokenVersion: user.TokenVersion, FamilyID: record.FamilyID, BindingHash: bindingHash})
	if err != nil {
		response.InternalError(c, "Could not create canvas session")
		return
	}
	ttl := time.Duration(h.auth.cfg.JWT.RefreshTokenExpireDays) * 24 * time.Hour
	if err := h.redis.Set(c.Request.Context(), canvasSessionKey(sessionToken), sessionData, ttl).Err(); err != nil {
		response.InternalError(c, "Could not store canvas session")
		return
	}
	h.setCookie(c, sessionToken, int(ttl.Seconds()))
	response.Success(c, gin.H{"id": user.ID, "username": user.Username, "email": user.Email})
}

func (h *CanvasAuthHandler) setCookie(c *gin.Context, value string, maxAge int) {
	secure := !strings.HasPrefix(h.auth.cfg.CanvasOrigin, "http://")
	http.SetCookie(c.Writer, &http.Cookie{
		Name: canvasCookieName, Value: value, Path: canvasCookiePath,
		MaxAge: maxAge, HttpOnly: true, Secure: secure, SameSite: http.SameSiteLaxMode,
	})
}

// Session 只返回当前用户资料，不向画布传递可用于后台接口的令牌。
func (h *CanvasAuthHandler) Session(c *gin.Context) {
	if !h.enabled() {
		response.NotFound(c, "Canvas login is not configured")
		return
	}
	token, err := c.Cookie(canvasCookieName)
	if err != nil {
		response.Unauthorized(c, "Canvas login is required")
		return
	}
	user, err := h.readSession(c, token)
	if err != nil {
		response.Unauthorized(c, "Canvas session has expired")
		return
	}
	response.Success(c, gin.H{"id": user.ID, "username": user.Username, "email": user.Email})
}

// readSession 核对画布会话、来源登录家族及最新账号状态。
func (h *CanvasAuthHandler) readSession(c *gin.Context, token string) (*service.User, error) {
	if len(token) != 43 {
		return nil, errors.New("invalid canvas session")
	}
	encoded, err := h.redis.Get(c.Request.Context(), canvasSessionKey(token)).Result()
	if err != nil {
		return nil, err
	}
	var record canvasSessionRecord
	if json.Unmarshal([]byte(encoded), &record) != nil || record.UserID <= 0 || record.FamilyID == "" {
		return nil, errors.New("invalid canvas session")
	}
	active, err := h.auth.authService.HasActiveRefreshFamily(c.Request.Context(), record.UserID, record.FamilyID)
	if err != nil || !active {
		return nil, errors.New("source login session expired")
	}
	// 开启会话绑定时，缺少签发时的指纹或当前请求指纹都必须拒绝，不能跳过校验。
	if h.auth.settingSvc != nil && h.auth.settingSvc.IsSessionBindingEnabled(c.Request.Context()) && !validCanvasSessionBinding(record.BindingHash, service.SessionBindingFromContext(c.Request.Context())) {
		_ = h.auth.authService.RevokeSessionFamily(c.Request.Context(), record.FamilyID)
		return nil, errors.New("canvas session binding mismatch")
	}
	user, err := h.auth.userService.GetByID(c.Request.Context(), record.UserID)
	if err != nil || user == nil || !user.IsActive() || user.TokenVersion != record.TokenVersion {
		return nil, errors.New("user session expired")
	}
	return user, nil
}

// expected 是签发时的指纹哈希，current 是请求指纹；任一缺失均不能通过绑定校验。
func validCanvasSessionBinding(expected string, current *service.SessionBinding) bool {
	return expected != "" && current != nil && current.Hash() == expected
}

// Logout 仅撤销画布 Cookie 对应的会话，不影响同一账号的中转站登录。
func (h *CanvasAuthHandler) Logout(c *gin.Context) {
	if !h.validCanvasOrigin(c) {
		response.Forbidden(c, "Canvas origin is not allowed")
		return
	}
	if token, err := c.Cookie(canvasCookieName); err == nil {
		if err := h.redis.Del(c.Request.Context(), canvasSessionKey(token)).Err(); err != nil {
			response.InternalError(c, "Could not revoke canvas session")
			return
		}
	}
	h.setCookie(c, "", -1)
	response.Success(c, gin.H{"message": "Logged out"})
}

type canvasManifestWrite struct {
	Version int64           `json:"version"`
	Data    json.RawMessage `json:"data"`
}

func canvasSyncDomain(value string) bool {
	return value == "canvas" || value == "assets"
}

// syncUser 以 Cookie 为准；同步请求还需匹配标签页持有的账号 ID，防止跨标签切换时串写。
func (h *CanvasAuthHandler) syncUser(c *gin.Context, matchClient bool) (*service.User, bool) {
	if !h.enabled() || h.auth.canvasSyncRepo == nil {
		response.NotFound(c, "Canvas sync is not configured")
		return nil, false
	}
	token, err := c.Cookie(canvasCookieName)
	if err != nil {
		response.Unauthorized(c, "Canvas login is required")
		return nil, false
	}
	user, err := h.readSession(c, token)
	if err != nil {
		response.Unauthorized(c, "Canvas session has expired")
		return nil, false
	}
	if matchClient && c.GetHeader("X-Canvas-Account-ID") != strconv.FormatInt(user.ID, 10) {
		response.Forbidden(c, "Canvas account has changed")
		return nil, false
	}
	return user, true
}

func (h *CanvasAuthHandler) GetManifest(c *gin.Context) {
	if !canvasSyncDomain(c.Param("domain")) {
		response.NotFound(c, "Unknown canvas sync domain")
		return
	}
	user, ok := h.syncUser(c, true)
	if !ok {
		return
	}
	manifest, err := h.auth.canvasSyncRepo.GetManifest(c.Request.Context(), user.ID, c.Param("domain"))
	if err != nil {
		response.InternalError(c, "Could not load canvas data")
		return
	}
	response.Success(c, manifest)
}

func (h *CanvasAuthHandler) PutManifest(c *gin.Context) {
	if !h.validCanvasOrigin(c) {
		response.Forbidden(c, "Canvas origin is not allowed")
		return
	}
	if !canvasSyncDomain(c.Param("domain")) {
		response.NotFound(c, "Unknown canvas sync domain")
		return
	}
	user, ok := h.syncUser(c, true)
	if !ok {
		return
	}
	var req canvasManifestWrite
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid canvas manifest")
		return
	}
	req.Data = bytes.TrimSpace(req.Data)
	if req.Version < 0 || len(req.Data) == 0 || req.Data[0] != '{' || !json.Valid(req.Data) {
		response.BadRequest(c, "Invalid canvas manifest")
		return
	}
	manifest, err := h.auth.canvasSyncRepo.PutManifest(c.Request.Context(), user.ID, c.Param("domain"), req.Version, req.Data)
	if errors.Is(err, service.ErrCanvasSyncConflict) {
		current, readErr := h.auth.canvasSyncRepo.GetManifest(c.Request.Context(), user.ID, c.Param("domain"))
		if readErr != nil {
			response.InternalError(c, "Could not load current canvas data")
			return
		}
		c.JSON(http.StatusConflict, response.Response{Code: http.StatusConflict, Message: "Canvas data changed on another device", Data: current})
		return
	}
	if err != nil {
		response.InternalError(c, "Could not save canvas data")
		return
	}
	response.Success(c, manifest)
}

// ListFiles 只暴露当前账号的文件元数据，不提供对象存储地址或凭证。
func (h *CanvasAuthHandler) ListFiles(c *gin.Context) {
	user, ok := h.syncUser(c, true)
	if !ok {
		return
	}
	files, err := h.auth.canvasSyncRepo.ListFiles(c.Request.Context(), user.ID)
	if err != nil {
		response.InternalError(c, "Could not list canvas files")
		return
	}
	response.Success(c, files)
}

// UploadFile 以原始请求体接收媒体；storageKey 只能是画布生成的有限字符标识。
func (h *CanvasAuthHandler) UploadFile(c *gin.Context) {
	if !h.validCanvasOrigin(c) {
		response.Forbidden(c, "Canvas origin is not allowed")
		return
	}
	user, ok := h.syncUser(c, true)
	if !ok {
		return
	}
	storageKey := c.Param("storageKey")
	if !canvasStorageKeyPattern.MatchString(storageKey) {
		response.BadRequest(c, "Invalid canvas storage key")
		return
	}
	if c.Request.ContentLength > service.CanvasFileMaxBytes {
		c.JSON(http.StatusRequestEntityTooLarge, response.Response{Code: http.StatusRequestEntityTooLarge, Message: "Canvas file exceeds 200 MB"})
		return
	}
	mimeType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if err != nil || mimeType == "" || len(mimeType) > 128 {
		response.BadRequest(c, "Invalid media type")
		return
	}
	file, err := h.auth.canvasSyncRepo.PutFile(c.Request.Context(), user.ID, storageKey, mimeType, c.Request.Body)
	switch {
	case errors.Is(err, service.ErrCanvasFileTooLarge):
		c.JSON(http.StatusRequestEntityTooLarge, response.Response{Code: http.StatusRequestEntityTooLarge, Message: "Canvas file exceeds 200 MB"})
	case errors.Is(err, service.ErrCanvasQuotaExceeded):
		c.JSON(http.StatusInsufficientStorage, response.Response{Code: http.StatusInsufficientStorage, Message: "Canvas account exceeds 5 GB"})
	case errors.Is(err, service.ErrCanvasFileConflict):
		c.JSON(http.StatusConflict, response.Response{Code: http.StatusConflict, Message: "Canvas file key already exists"})
	case errors.Is(err, service.ErrCanvasStorageUnavailable):
		c.JSON(http.StatusServiceUnavailable, response.Response{Code: http.StatusServiceUnavailable, Message: "Canvas media storage is not configured"})
	case err != nil:
		response.InternalError(c, "Could not upload canvas file")
	default:
		response.Success(c, file)
	}
}

func (h *CanvasAuthHandler) DownloadFile(c *gin.Context) {
	user, ok := h.syncUser(c, true)
	if !ok {
		return
	}
	storageKey := c.Param("storageKey")
	if !canvasStorageKeyPattern.MatchString(storageKey) {
		response.BadRequest(c, "Invalid canvas storage key")
		return
	}
	body, file, err := h.auth.canvasSyncRepo.OpenFile(c.Request.Context(), user.ID, storageKey)
	switch {
	case errors.Is(err, service.ErrCanvasFileNotFound):
		response.NotFound(c, "Canvas file not found")
	case errors.Is(err, service.ErrCanvasStorageUnavailable):
		c.JSON(http.StatusServiceUnavailable, response.Response{Code: http.StatusServiceUnavailable, Message: "Canvas media storage is not configured"})
	case err != nil:
		response.InternalError(c, "Could not download canvas file")
	default:
		defer body.Close()
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Content-Disposition", "attachment")
		c.DataFromReader(http.StatusOK, file.Bytes, file.MimeType, io.LimitReader(body, file.Bytes), nil)
	}
}

func (h *CanvasAuthHandler) DeleteFile(c *gin.Context) {
	if !h.validCanvasOrigin(c) {
		response.Forbidden(c, "Canvas origin is not allowed")
		return
	}
	user, ok := h.syncUser(c, true)
	if !ok {
		return
	}
	storageKey := c.Param("storageKey")
	if !canvasStorageKeyPattern.MatchString(storageKey) {
		response.BadRequest(c, "Invalid canvas storage key")
		return
	}
	err := h.auth.canvasSyncRepo.DeleteFile(c.Request.Context(), user.ID, storageKey)
	switch {
	case errors.Is(err, service.ErrCanvasFileNotFound):
		response.NotFound(c, "Canvas file not found")
	case errors.Is(err, service.ErrCanvasFileReferenced):
		c.JSON(http.StatusConflict, response.Response{Code: http.StatusConflict, Message: "Canvas file is still used by a project or asset"})
	case errors.Is(err, service.ErrCanvasStorageUnavailable):
		c.JSON(http.StatusServiceUnavailable, response.Response{Code: http.StatusServiceUnavailable, Message: "Canvas media storage is not configured"})
	case err != nil:
		response.InternalError(c, "Could not delete canvas file")
	default:
		response.Success(c, gin.H{"deleted": true})
	}
}

// 与现有网关路由一致。最终模型白名单、额度及账号调度仍由网关执行。
type canvasCapabilities struct {
	Image bool `json:"image"`
	Video bool `json:"video"`
	Audio bool `json:"audio"`
}

func canvasGroupCapabilities(group *service.Group) canvasCapabilities {
	if group == nil || !group.IsActive() {
		return canvasCapabilities{}
	}
	grok := group.Platform == service.PlatformGrok
	composite := group.Platform == service.PlatformComposite
	return canvasCapabilities{
		Image: grok || composite || group.Platform == service.PlatformOpenAI,
		Video: grok || composite,
		Audio: grok,
	}
}

// ListKeys 只给画布返回展示和选择所需的字段，绝不序列化 APIKey.Key。
func (h *CanvasAuthHandler) ListKeys(c *gin.Context) {
	user, ok := h.syncUser(c, true)
	if !ok {
		return
	}
	if h.auth.canvasKeyService == nil {
		response.NotFound(c, "Canvas keys are not configured")
		return
	}
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 {
		response.BadRequest(c, "Invalid page")
		return
	}
	keys, result, err := h.auth.canvasKeyService.List(c.Request.Context(), user.ID, pagination.PaginationParams{Page: page, PageSize: 100}, service.APIKeyListFilters{})
	if err != nil {
		response.InternalError(c, "Could not list canvas keys")
		return
	}
	type keySummary struct {
		ID           int64              `json:"id"`
		Name         string             `json:"name"`
		Status       string             `json:"status"`
		Available    bool               `json:"available"`
		ExpiresAt    *time.Time         `json:"expires_at,omitempty"`
		GroupName    string             `json:"group_name,omitempty"`
		GrokTTS      bool               `json:"grok_tts,omitempty"`
		Capabilities canvasCapabilities `json:"capabilities"`
	}
	out := make([]keySummary, 0, len(keys))
	for _, key := range keys {
		item := keySummary{ID: key.ID, Name: key.Name, Status: key.Status, Available: key.IsActive() && !key.IsExpired() && !key.IsQuotaExhausted(), ExpiresAt: key.ExpiresAt}
		if key.Group != nil {
			item.GroupName = key.Group.Name
			// 独立语音端点不在模型列表中，只有 Grok 分组能使用。
			item.Capabilities = canvasGroupCapabilities(key.Group)
			item.GrokTTS = item.Capabilities.Audio
			item.Available = item.Available && key.Group.IsActive()
		}
		out = append(out, item)
	}
	response.Success(c, gin.H{"items": out, "total": result.Total, "page": page})
}

func allowedCanvasGatewayPath(method, target string) bool {
	if method == http.MethodGet {
		return target == "/v1/models" || canvasVideoPathPattern.MatchString(target)
	}
	if method != http.MethodPost {
		return false
	}
	switch target {
	case "/v1/chat/completions", "/v1/responses", "/v1/images/generations", "/v1/images/edits", "/v1/videos", "/v1/tts":
		return true
	default:
		return false
	}
}

// Gateway 用账号 Cookie 选 Key，再交给原网关完整执行鉴权、模型权限、计费和日志。
func (h *CanvasAuthHandler) Gateway(engine *gin.Engine) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method != http.MethodGet && !h.validCanvasOrigin(c) {
			response.Forbidden(c, "Canvas origin is not allowed")
			return
		}
		if origin := c.GetHeader("Origin"); origin != "" && !h.validCanvasOrigin(c) {
			response.Forbidden(c, "Canvas origin is not allowed")
			return
		}
		user, ok := h.syncUser(c, false)
		if !ok {
			return
		}
		if h.auth.canvasKeyService == nil {
			response.NotFound(c, "Canvas keys are not configured")
			return
		}
		keyID, err := strconv.ParseInt(c.Param("keyID"), 10, 64)
		if err != nil || keyID <= 0 {
			response.BadRequest(c, "Invalid key ID")
			return
		}
		target := c.Param("path")
		if !allowedCanvasGatewayPath(c.Request.Method, target) {
			response.NotFound(c, "Canvas gateway path is not allowed")
			return
		}
		key, err := h.auth.canvasKeyService.GetByID(c.Request.Context(), keyID)
		if err != nil || key == nil || key.UserID != user.ID {
			response.NotFound(c, "Canvas key not found")
			return
		}
		if !key.IsActive() || key.IsExpired() || key.IsQuotaExhausted() {
			response.Forbidden(c, "Canvas key is unavailable")
			return
		}
		caps := canvasGroupCapabilities(key.Group)
		if (strings.HasPrefix(target, "/v1/videos") && !caps.Video) ||
			(strings.HasPrefix(target, "/v1/images/") && !caps.Image) ||
			(target == "/v1/tts" && !caps.Audio) {
			response.Forbidden(c, "Canvas operation is unavailable for this group")
			return
		}
		request := c.Request.Clone(c.Request.Context())
		request.URL.Path = target
		request.URL.RawPath = ""
		query := request.URL.Query()
		query.Del("key")
		query.Del("api_key")
		request.URL.RawQuery = query.Encode()
		request.Header.Del("Cookie")
		request.Header.Del("x-api-key")
		request.Header.Del("x-goog-api-key")
		request.Header.Set("Authorization", "Bearer "+key.Key)
		engine.ServeHTTP(c.Writer, request)
	}
}
