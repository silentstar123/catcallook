package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt"
	"github.com/silentstar123/catcal-looking/configs"
)

type UserService struct {
	mainServerURL string
	authSecret    string
}

type UserInfo struct {
	ID       uint   `json:"id"`
	Account  string `json:"account"`
	NickName string `json:"nickname"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Role     string `json:"role"`
	Status   int    `json:"status"`
	Avatar   struct {
		MediaType string `json:"mediaType"`
		Name      string `json:"name"`
		Path      string `json:"path"`
	} `json:"avatar"`
}

type JWTClaims struct {
	Role     string `json:"role"`
	Username string `json:"username"`
	Account  string `json:"account"`
	Email    string `json:"email"`
	jwt.StandardClaims
}

func NewUserService() *UserService {
	return &UserService{
		mainServerURL: configs.GlobalConfig.MainServer.APIURL,
		authSecret:    configs.GlobalConfig.MainServer.AuthSecret,
	}
}

// ValidateToken 验证JWT token并返回用户信息
func (s *UserService) ValidateToken(tokenString string) (*UserInfo, error) {
	// 解析JWT token
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.authSecret), nil
	})

	if err != nil {
		return nil, fmt.Errorf("token parse error: %v", err)
	}

	if !token.Valid {
		return nil, fmt.Errorf("token is not valid")
	}

	claims, ok := token.Claims.(*JWTClaims)
	if !ok {
		return nil, fmt.Errorf("invalid token claims")
	}

	// 调用主服务器API获取用户详细信息
	userInfo, err := s.GetUserByAccount(claims.Account)
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %v", err)
	}

	return userInfo, nil
}

// GetUserByAccount 通过账号从主服务器获取用户信息
func (s *UserService) GetUserByAccount(account string) (*UserInfo, error) {
	url := fmt.Sprintf("%s/users/%s", s.mainServerURL, account)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to get user info: %d", resp.StatusCode)
	}

	var response struct {
		Success bool     `json:"success"`
		Code    int      `json:"code"`
		Data    UserInfo `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return nil, err
	}

	if !response.Success || response.Code != 200 {
		return nil, fmt.Errorf("API error: %d", response.Code)
	}

	return &response.Data, nil
}

// CheckUserPermission 检查用户权限
func (s *UserService) CheckUserPermission(userInfo *UserInfo, requiredRoles ...string) bool {
	if userInfo.Status != 1 {
		return false // 用户被禁用
	}

	if len(requiredRoles) == 0 {
		return true // 没有特定角色要求
	}

	for _, role := range requiredRoles {
		if userInfo.Role == role {
			return true
		}
	}

	return false
}

// IsStreamer 检查用户是否是主播
func (s *UserService) IsStreamer(userInfo *UserInfo) bool {
	return s.CheckUserPermission(userInfo, "admin", "shop", "streamer")
}

// IsAdmin 检查用户是否是管理员
func (s *UserService) IsAdmin(userInfo *UserInfo) bool {
	return s.CheckUserPermission(userInfo, "admin")
}
