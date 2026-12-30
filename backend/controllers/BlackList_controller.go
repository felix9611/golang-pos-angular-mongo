package controllers

import (
	"golang-pos-mongo-backend/backend/auth"
	"golang-pos-mongo-backend/backend/dto"
	"golang-pos-mongo-backend/backend/models"
	"golang-pos-mongo-backend/backend/services"
	"net/http"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
)

// @Summary      Create one Blacklist record
// @Description  Create one Blacklist record
// @Tags         Blacklists
// @Accept       json
// @Produce      json
// @Param        request  body      models.Blacklist  true  "Blacklist Request Body"
// @Success      200      {object}  dto.GeneralCreateResponseBody
// @Router      /base/blacklist/create [post]
func CreateBlacklistRecord(c *gin.Context) {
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
		var blackListsDto models.BlackLists
		if err := c.ShouldBindJSON(&blackListsDto); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		result, err := services.CreateBlacklistRecord(&blackListsDto)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, result)
	}
}

// @Summary      Get one Blacklist record by id
// @Description  Get one Blacklist record by id
// @Tags         Blacklists
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "Blacklist ID"
// @Success      200      {object}  models.Blacklists
// @Router       /base/blacklist/one/{id} [get]
func GetBlacklistRecordById(c *gin.Context) {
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
		result, err := services.GetOneBlacklistRecord(id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, result)
	}
}

// @Summary      Delete one Blacklist record by id
// @Description  Delete one Blacklist record by id
// @Tags         Blacklists
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "Blacklist ID"
// @Success      200      {object}  dto.GeneralUpdateInactiveResponseBody
// @Router      /base/blacklist/void/{id} [delete]
func InactiveBlacklistRecord(c *gin.Context) {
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
		result, err := services.VoidBlacklistRecord(id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, result)
	}
}

// @Summary      List Blacklists
// @Description  List Blacklists
// @Tags         Blacklists
// @Accept       json
// @Produce      json
// @Param        request  body      dto.BlackListsDto  true  "List Blacklists Request Body"
// @Success      200      {object}  dto.BlackListsListing
// @Router       /sys/blacklist/list [post]
func ListPageBlacklistRecords(c *gin.Context) {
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
		var blacklistPageDto dto.BlackListsDto
		if err := c.ShouldBindJSON(&blacklistPageDto); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		blacklists, err := services.ListBlacklistRecords(&blacklistPageDto)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to load blacklists"})
			return
		}
		c.JSON(http.StatusOK, blacklists)
	}
}

// @Summary      Update one Blacklist record
// @Description  Update one Blacklist record
// @Tags         Blacklists
// @Accept       json
// @Produce      json
// @Param        request  body      models.Blacklists  true  "Blacklist Request Body for update"
// @Success      200      {object}  dto.GeneralUpdateInactiveResponseBody
// @Router      /base/blacklist/update [post]
func UpdateBlacklistRecord(c *gin.Context) {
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
		var blacklist models.BlackLists
		if err := c.ShouldBindJSON(&blacklist); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		result, err := services.UpdateBlackListRecord(&blacklist)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, result)
	}
}

func RegisterBlacklistRoutes(rg *gin.RouterGroup, handle *jwt.GinJWTMiddleware) {
	BlacklistGroup := rg.Group("/base/blacklist", handle.MiddlewareFunc())
	{
		BlacklistGroup.POST("/create", CreateBlacklistRecord)
		BlacklistGroup.GET("/one/:id", GetBlacklistRecordById)
		BlacklistGroup.DELETE("/remove/:id", InactiveBlacklistRecord)
		BlacklistGroup.POST("/list", ListPageBlacklistRecords)
		BlacklistGroup.POST("/update", UpdateBlacklistRecord)
	}
}
