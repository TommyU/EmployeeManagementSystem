package middleware

import (
	"employmanagement/ems/internal/config"
	bizerr "employmanagement/ems/internal/pkg/errors"
	"employmanagement/ems/internal/pkg/response"
	"employmanagement/ems/internal/pkg/session"

	"github.com/gin-gonic/gin"
)

const ctxUserKey = "session_info"

func AuthRequired(store *session.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie("ems_session")
		if err != nil || token == "" {
			response.Fail(c, 401, bizerr.CodeForbidden, "未登录或会话已过期")
			c.Abort()
			return
		}
		info, err := store.Get(c.Request.Context(), token)
		if err != nil {
			if be, ok := err.(*bizerr.BizError); ok {
				response.Fail(c, 401, be.Code, be.Message)
			} else {
				response.InternalError(c)
			}
			c.Abort()
			return
		}
		c.Set(ctxUserKey, info)
		c.Next()
	}
}

func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		info := GetSession(c)
		if info == nil || info.Role != "admin" {
			response.Fail(c, 403, bizerr.CodeForbidden, "无权限")
			c.Abort()
			return
		}
		c.Next()
	}
}

func GetSession(c *gin.Context) *session.Info {
	v, ok := c.Get(ctxUserKey)
	if !ok {
		return nil
	}
	info, _ := v.(*session.Info)
	return info
}

func SetSessionCookie(c *gin.Context, cfg *config.Config, token string) {
	cookieName := cfg.Session.CookieName
	if cookieName == "" {
		cookieName = "ems_session"
	}
	maxAge := cfg.Session.TTLSeconds
	secure := !cfg.IsDebug()
	c.SetSameSite(2) //  :DefaultMode=1、LaxMode=2、StrictMode=3、NoneMode=4 debug: Secure=false，必须用 Lax（None 要求 Secure，HTTP 下会被浏览器丢弃）
	c.SetCookie(cookieName, token, maxAge, "/", "", secure, true)
}
