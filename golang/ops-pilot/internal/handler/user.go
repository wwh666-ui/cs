package handler

import (
	"ops-pilot/internal/dao"
	"ops-pilot/internal/model"
	"ops-pilot/pkg/auth"
	"ops-pilot/pkg/response"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type CreateUserRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
	Nickname string `json:"nickname"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
}

// Login 登录
func Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	var user model.User
	if err := dao.DB.Where("username = ?", req.Username).First(&user).Error; err != nil {
		response.Fail(c, "用户名或密码错误")
		return
	}

	// 验证密码
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		response.Fail(c, "用户名或密码错误")
		return
	}

	// 生成token
	token, err := auth.GenerateToken(user.ID, user.Username)
	if err != nil {
		response.ServerError(c, "生成令牌失败")
		return
	}

	response.Success(c, gin.H{
		"token": token,
		"user": gin.H{
			"id":       user.ID,
			"username": user.Username,
			"nickname": user.Nickname,
			"email":    user.Email,
		},
	})
}

// GetUserInfo 获取当前用户信息
func GetUserInfo(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var user model.User
	if err := dao.DB.First(&user, userID).Error; err != nil {
		response.NotFound(c, "用户不存在")
		return
	}

	response.Success(c, gin.H{
		"id":       user.ID,
		"username": user.Username,
		"nickname": user.Nickname,
		"email":    user.Email,
		"phone":    user.Phone,
		"avatar":   user.Avatar,
	})
}

// Logout 登出
func Logout(c *gin.Context) {
	response.SuccessWithMessage(c, "登出成功", nil)
}

// GetUserList 用户列表
func GetUserList(c *gin.Context) {
	var users []model.User
	dao.DB.Find(&users)

	var result []gin.H
	for _, u := range users {
		result = append(result, gin.H{
			"id":       u.ID,
			"username": u.Username,
			"nickname": u.Nickname,
			"email":    u.Email,
			"status":   u.Status,
		})
	}

	response.Success(c, result)
}

// CreateUser 创建用户
func CreateUser(c *gin.Context) {
	var req CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误: "+err.Error())
		return
	}

	// 检查用户名是否存在
	var count int64
	dao.DB.Model(&model.User{}).Where("username = ?", req.Username).Count(&count)
	if count > 0 {
		response.Fail(c, "用户名已存在")
		return
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		response.ServerError(c, "密码加密失败")
		return
	}

	user := model.User{
		Username: req.Username,
		Password: string(hashedPassword),
		Nickname: req.Nickname,
		Email:    req.Email,
		Phone:    req.Phone,
	}

	if err := dao.DB.Create(&user).Error; err != nil {
		response.ServerError(c, "创建用户失败")
		return
	}

	response.Success(c, gin.H{"id": user.ID})
}

// UpdateUser 更新用户
func UpdateUser(c *gin.Context) {
	response.Success(c, nil)
}

// DeleteUser 删除用户
func DeleteUser(c *gin.Context) {
	response.Success(c, nil)
}

// GetRoleList 角色列表
func GetRoleList(c *gin.Context) {
	var roles []model.Role
	dao.DB.Find(&roles)
	response.Success(c, roles)
}

// GetMenuList 菜单列表
func GetMenuList(c *gin.Context) {
	var menus []model.Menu
	dao.DB.Order("sort asc").Find(&menus)
	response.Success(c, menus)
}
