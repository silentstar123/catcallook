package middleware

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/silentstar123/catcal-looking/app/services"
)

func AuthMiddleware(userService *services.UserService) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return echo.NewHTTPError(http.StatusUnauthorized, "Authorization header required")
			}

			// 直接使用Authorization header的值作为token，不要求Bearer前缀
			tokenString := authHeader

			// 验证token并获取用户信息
			userInfo, err := userService.ValidateToken(tokenString)
			if err != nil {
				return echo.NewHTTPError(http.StatusUnauthorized, "Invalid token")
			}

			// 设置用户信息到上下文
			c.Set("user_info", userInfo)
			c.Set("user_id", userInfo.ID)
			c.Set("account", userInfo.Account)
			c.Set("username", userInfo.NickName)
			c.Set("role", userInfo.Role)

			return next(c)
		}
	}
}

func AdminMiddleware(userService *services.UserService) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			userInfo := c.Get("user_info").(*services.UserInfo)
			if !userService.IsAdmin(userInfo) {
				return echo.NewHTTPError(http.StatusForbidden, "Admin access required")
			}
			return next(c)
		}
	}
}

func StreamerMiddleware(userService *services.UserService) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			userInfo := c.Get("user_info").(*services.UserInfo)
			if !userService.IsStreamer(userInfo) {
				return echo.NewHTTPError(http.StatusForbidden, "Streamer access required")
			}
			return next(c)
		}
	}
}
