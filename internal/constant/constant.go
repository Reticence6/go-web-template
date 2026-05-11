package constant

const (
	// CtxUserIDKey Gin Context 中保存用户 ID 的 key
	CtxUserIDKey = "user_id"

	// AuthorizationHeader 请求头 Authorization
	AuthorizationHeader = "Authorization"

	// BearerPrefix Authorization: Bearer <token>
	BearerPrefix = "Bearer"

	// TokenCookieName Cookie 中保存 token 的名称
	TokenCookieName = "token"
)
