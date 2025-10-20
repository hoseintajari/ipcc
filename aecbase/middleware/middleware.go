package middleware

import (
	"bytes"
	"company/ipcc/aecbase/access"
	"company/ipcc/aecbase/casbin"
	"company/ipcc/aecbase/db"
	"company/ipcc/aecbase/jwt"
	"company/ipcc/aecbase/log"
	"company/ipcc/aecbase/translate"
	"context"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/mssola/user_agent"
)

type Global struct {
	echo.Context
	Body  map[string]interface{}
	Start time.Time
}

// InitContext : initialize global context
func InitContext(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		g := &Global{Context: c, Start: time.Now()}
		g.loadBody(c)

		return next(g)
	}
}

func (g *Global) loadBody(c echo.Context) {

	var bodyBytes []byte
	bodyBytes, err := io.ReadAll(c.Request().Body)

	if err != nil {
		return
	}

	c.Request().Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
	body := make(map[string]interface{})
	if c.Request().Method == "POST" || c.Request().Method == "PUT" {
		if err := c.Bind(&body); err != nil {
			if len(bodyBytes) > 0 {
				body["key"] = string(bodyBytes)

			} else {
				return

			}
		}
	}

	//mask password in logs
	if _, ok := body["password"]; ok {
		body["password"] = maskPassword(body["password"])
	}
	g.Body = body

	c.Request().Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

}

// CheckUser : check if user is logged in
func CheckUser(tokenHeaderKey, langHeaderKey, defaultLang string, jwtConf *jwt.Config) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			token := c.Request().Header.Get(tokenHeaderKey)
			g := c.(*Global)
			ctx := log.NewContextWithValue(c.Request().Context(), g.Body, nil, "", 0, c.Request().RequestURI, c.Request().Method, log.HandlerLayerType, "", c.Request().UserAgent(), c.RealIP(), c.Request().Referer(), g.Start)
			lang := c.Request().Header.Get(langHeaderKey)
			if lang == "" {
				lang = defaultLang
			}
			ctx = context.WithValue(ctx, langHeaderKey, lang)
			userAgentString := c.Request().Header.Get("User-Agent")
			ua := user_agent.New(userAgentString)
			browserName, _ := ua.Browser()
			ctx = context.WithValue(ctx, "user-agent", browserName)
			if token == "" {
				c.SetRequest(c.Request().WithContext(ctx))
				return next(c)
			}
			user, err := jwtConf.ParseAccessToken(token)
			if err != nil {
				c.SetRequest(c.Request().WithContext(ctx))
				return next(c)
			}
			ctx = log.SetUserIdToLoggerContext(ctx, user.ID)
			ctx = context.WithValue(ctx, "user-token", user)

			c.SetRequest(c.Request().WithContext(ctx))
			c.Set("user-token", user)

			return next(c)
		}
	}
}

// LoginRequired : check if user is logged in
func LoginRequired(isTranslateEnable bool) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			user := c.Get("user-token")
			if user == nil {
				errMsg := "Unauthorized"
				if isTranslateEnable {
					errMsg = translate.Translate(c.Request().Context(), errMsg)
				}
				return c.JSON(401, echo.Map{"error": errMsg})
			}

			return next(c)
		}
	}
}

// NotLoginRequired : return ok if user not logged in
func NotLoginRequired(isTranslateEnable bool) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			user := c.Get("user-token")
			if user == nil {
				return next(c)
			}
			errMsg := "Forbidden"
			if isTranslateEnable {
				errMsg = translate.Translate(c.Request().Context(), errMsg)
			}
			return c.JSON(403, echo.Map{"error": errMsg})
		}
	}
}

// AdminRequired : check if user is admin
func AdminRequired(isTranslateEnable bool) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			user, ok := c.Get("user-token").(*jwt.UserToken)
			if !ok || user == nil {
				errMsg := "Unauthorized"
				if isTranslateEnable {
					errMsg = translate.Translate(c.Request().Context(), errMsg)
				}
				return c.JSON(401, echo.Map{"error": errMsg})
			}

			if !user.IsAdmin {
				errMsg := "Forbidden"
				if isTranslateEnable {
					errMsg = translate.Translate(c.Request().Context(), errMsg)
				}
				return c.JSON(403, echo.Map{"error": errMsg})
			}

			return next(c)
		}
	}
}

func maskPassword(password interface{}) string {
	if password == nil {
		return ""
	}
	pass, ok := password.(string)
	if !ok {
		return ""
	}
	return strings.Repeat("*", len(pass))
}

// CheckPermissionByCasbin : check permission by casbin
func CheckPermissionByCasbin(isTranslateEnable bool, perms ...string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			user, ok := c.Get("user-token").(*jwt.UserToken)
			if !ok {
				errMsg := "Unauthorized"
				if isTranslateEnable {
					errMsg = translate.Translate(c.Request().Context(), errMsg)
				}
				return c.JSON(401, echo.Map{"error": errMsg})
			}
			if user.IsAdmin {
				return next(c)
			}

			enforcer := casbin.GetCasbin().Enforcer
			action := getAction(c)

			roles, err := casbin.GetCasbin().GetRolesForUser(user.ID)
			if err != nil {
				errMsg := "Forbidden"
				if isTranslateEnable {
					errMsg = translate.Translate(c.Request().Context(), errMsg)
				}
				return c.JSON(403, echo.Map{"error": errMsg})
			}

			for _, role := range roles {
				if role == "" {
					continue
				}
				for _, perm := range perms {
					if ok, _ := enforcer.Enforce(role, perm, action); ok {
						return next(c)
					}
				}
			}
			errMsg := "Forbidden"
			if isTranslateEnable {
				errMsg = translate.Translate(c.Request().Context(), errMsg)
			}
			return c.JSON(403, echo.Map{"error": errMsg})
		}
	}
}

func getAction(c echo.Context) string {
	var action string
	switch c.Request().Method {
	case http.MethodGet:
		action = access.ReadAction
	case http.MethodPut:
		action = access.UpdateAction
	case http.MethodPost:
		action = access.WriteAction
	case http.MethodDelete:
		action = access.DeleteAction
	}

	url := c.Request().RequestURI

	if strings.Contains(url, "/load") || strings.Contains(url, "/list") || strings.Contains(url, "/report") || strings.Contains(url, "/agent-report") || strings.Contains(url, "agent-state/toggle") {
		action = access.ReadAction
	}
	if a := c.Get("action"); a != nil {
		action = a.(string)
	}

	return action

}

// IsCallCenterAgent :  check user has extension number
func IsCallCenterAgent(isTranslateEnable bool) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			user, ok := c.Get("user-token").(*jwt.UserToken)
			if !ok {
				errMsg := "Unauthorized"
				if isTranslateEnable {
					errMsg = translate.Translate(c.Request().Context(), errMsg)
				}
				return c.JSON(401, echo.Map{"error": errMsg})
			}

			extension := user.Properties["extensionNumber"]
			if extension == "" {
				errMsg := "Forbidden"
				if isTranslateEnable {
					errMsg = translate.Translate(c.Request().Context(), errMsg)
				}
				return c.JSON(403, echo.Map{"error": errMsg})
			}
			return next(c)
		}
	}
}

func UserHasRefreshToken(isTranslateEnable bool) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			tokenDB, err := db.GETRedisDB("token")
			if err != nil {
				errMsg := err.Error()
				if isTranslateEnable {
					errMsg = translate.Translate(c.Request().Context(), errMsg)
				}
				return c.JSON(401, echo.Map{"error": errMsg})
			}
			user, ok := c.Get("user-token").(*jwt.UserToken)
			if !ok {
				errMsg := "Unauthorized"
				if isTranslateEnable {
					errMsg = translate.Translate(c.Request().Context(), errMsg)
				}
				return c.JSON(401, echo.Map{"error": errMsg})
			}

			if refreshToken := tokenDB.Client.Get(c.Request().Context(), user.ID).Val(); refreshToken == "" {
				ctx := log.SetResponseBodyToLoggerContext(c.Request().Context(), user)
				log.Error(ctx, "user has not refresh token")
				errMsg := "Unauthorized"
				if isTranslateEnable {
					errMsg = translate.Translate(c.Request().Context(), errMsg)
				}
				return c.JSON(401, echo.Map{"error": errMsg})
			}
			return next(c)
		}
	}
}
