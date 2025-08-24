package middleware

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/silentstar123/catcal-looking/api-server/app/services"
)

// AuthMiddleware 认证中间件
func AuthMiddleware(userService *services.UserService) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return echo.NewHTTPError(http.StatusUnauthorized, "Authorization header required")
			}

			// 简化验证：直接接受任何非空token
			tokenString := authHeader
			valid, err := userService.ValidateToken(tokenString)
			if err != nil || !valid {
				return echo.NewHTTPError(http.StatusUnauthorized, "Invalid token")
			}

			// 设置用户信息到上下文
			c.Set("user_info", map[string]interface{}{
				"id":       1,
				"account":  "test_user",
				"username": "Test User",
				"role":     "user",
			})

			return next(c)
		}
	}
}

// AdminMiddleware 管理员中间件
func AdminMiddleware(userService *services.UserService) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// 简化实现：直接允许访问
			return next(c)
		}
	}
}

// StreamerMiddleware 主播中间件
func StreamerMiddleware(userService *services.UserService) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// 简化实现：直接允许访问
			return next(c)
		}
	}
}
