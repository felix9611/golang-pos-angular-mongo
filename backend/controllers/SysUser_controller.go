package controllers

import (
	"golang-pos-mongo-backend/backend/auth"
	"golang-pos-mongo-backend/backend/dto"
	"golang-pos-mongo-backend/backend/models"
	"golang-pos-mongo-backend/backend/services"
	"net/http"

	//	"time"
	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
)

// @Summary      Create one Sys User
// @Description  Create one Sys User
// @Tags         Sys User
// @Accept       json
// @Produce      json
// @Param        request  body      models.SysUsers  true  "Sys User Request Body"
// @Success      200      {object}  dto.SysUserCreateResponseDto
// @Router      /sys/user/create [post]
func CreateSysUser(c *gin.Context) {
	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	var newUser dto.CreateUserBody
	if err := c.ShouldBindJSON(&newUser); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if user.SuperAdmin == false {
		c.JSON(403, gin.H{
			"error": "Access denied",
		})
	} else {
		id, err := services.CreateSysUser(&newUser.UserData)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Create failed"})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"id": id})
	}
}

// @Summary      Update one Sys User
// @Description  Update one Sys User
// @Tags         Sys User
// @Accept       json
// @Produce      json
// @Param        request  body      models.SysUsers  true  "Sys User Request Body for update"
// @Success      200      {object}  dto.GeneralUpdateInactiveResponseBody
// @Router      /sys/user/update [post]
func UpdateSysUserByID(c *gin.Context) {
	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	if !user.SuperAdmin {
		c.JSON(403, gin.H{
			"error": "Access denied",
		})
	} else {
		var user models.SysUsers
		if err := c.ShouldBindJSON(&user); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		if len(user.AvatarBase64) > 7*1024*1024 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Image size exceeds 5MB limit"})
			return
		}

		result, err := services.UpdateSysUserByID(&user)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update user"})
			return
		}

		c.JSON(http.StatusOK, result)
	}
}

// @Summary      Get one Sys User record by id
// @Description  Get one Sys User record by id
// @Tags         Sys User
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "Sys User ID"
// @Success      200      {object}  models.SysUsers
// @Router       /sys/user/one/{id} [get]
func GetSysUsersById(c *gin.Context) {
	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	if !user.SuperAdmin {
		c.JSON(403, gin.H{
			"error": "Access denied",
		})
	} else {
		id := c.Param("id")
		user, err := services.GetOneSysUserById(id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user"})
			return
		}
		c.JSON(http.StatusOK, user)
	}
}

// @Summary      Void one Sys User by id
// @Description  Void one Sys User by id
// @Tags         Sys User
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "User ID"
// @Success      200      {object}  dto.GeneralUpdateInactiveResponseBody
// @Router      /sys/user/{id} [delete]
func InactiveUserByID(c *gin.Context) {
	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	if !user.SuperAdmin {
		c.JSON(403, gin.H{
			"error": "Access denied",
		})
	} else {
		id := c.Param("id")
		result, err := services.InactiveUserByID(id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to inactive user"})
			return
		}

		c.JSON(http.StatusOK, result)
	}
}

// @Summary      List Sys Users
// @Description  List Sys Users
// @Tags         Sys User
// @Accept       json
// @Produce      json
// @Param        request  body      dto.SysUserPageDto  true  "List Sys Users Request Body"
// @Success      200      {object}  dto.SysUserList
// @Router       /sys/user/list [post]
func SysUserLists(c *gin.Context) {
	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	if user.SuperAdmin == true {
		var pageDto dto.SysUserPageDto
		if err := c.ShouldBindJSON(&pageDto); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		result, err := services.SysUserList(&pageDto)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user list"})
			return
		}

		c.JSON(http.StatusOK, result)
	} else {
		c.JSON(403, gin.H{
			"error": "Access denied",
		})
	}
}

// @Summary      Update one Sys User Avatar
// @Description  Update one Sys User Avatar
// @Tags         Sys User
// @Accept       json
// @Produce      json
// @Param        request  body      dto.SysUserAvatarUpdateDto  true  "Sys User Request Body for update"
// @Success      200      {object}  dto.GeneralUpdateResponse
// @Router      /sys/user/user-self/update-avatar [post]
func SysUserAvatarUpdate(c *gin.Context) {
	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	var avatarDto dto.SysUserAvatarUpdateDto
	if err := c.ShouldBindJSON(&avatarDto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if len(avatarDto.PhotoBase) > 7*1024*1024 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Image size exceeds 5MB limit"})
		return
	}

	if avatarDto.Username == user.Username {
		result, err := services.UserUpdateAvatar(avatarDto.Username, avatarDto.PhotoBase)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update avatar"})
			return
		}

		c.JSON(http.StatusOK, result)
	} else {
		c.JSON(403, gin.H{
			"error": "Not is same one user!",
		})
	}
}

// @Summary      Update one Sys User Password
// @Description  Update one Sys User Password
// @Tags         Sys User
// @Accept       json
// @Produce      json
// @Param        request  body      dto.SysUserUpdatePasswordDto  true  "Sys User Request Body for update"
// @Success      200      {object}  dto.GeneralUpdateResponse
// @Router      /sys/user/user-self/update-password [post]
func SysUserPasswordUpdate(c *gin.Context) {
	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	var passwordDto dto.SysUserUpdatePasswordDto
	if err := c.ShouldBindJSON(&passwordDto); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := services.UpdateUserPassword(user.Username, passwordDto.NewPassword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update password"})
		return
	}

	c.JSON(http.StatusOK, result)
}

func RegisterSysUserRoutes(rg *gin.RouterGroup, handle *jwt.GinJWTMiddleware) {
	userGroup := rg.Group("/sys/user", handle.MiddlewareFunc())
	{
		userGroup.POST("/create", CreateSysUser)
		userGroup.POST("/update-user", UpdateSysUserByID)
		userGroup.GET("/one/:id", GetSysUsersById)
		userGroup.DELETE("/:id", InactiveUserByID)
		userGroup.POST("/list", SysUserLists)
		userGroup.POST("/user-self/update-avatar", SysUserAvatarUpdate)
		userGroup.POST("/user-self/update-password", SysUserPasswordUpdate)
	}
}
