package controllers

import (
	"golang-pos-mongo-backend/backend/auth"
	"golang-pos-mongo-backend/backend/dto"
	"golang-pos-mongo-backend/backend/models"
	"golang-pos-mongo-backend/backend/services"
	"net/http"
	"slices"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// @Summary      Create one stock take form
// @Description  Create one stock take form
// @Tags         Stock Take
// @Accept       json
// @Produce      json
// @Param        request  body      models.StockTakes  true  "List Action Record Request Body"
// @Success      200      {object}  dto.GeneralCreateResponseBody
// @Router       /stock-take/create [post]
func CreateStockTakeApi(c *gin.Context) {
	var stockTake dto.CreateStockTakeForm
	if err := c.ShouldBindJSON(&stockTake); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	if !user.SuperAdmin {
		placeID, err := primitive.ObjectIDFromHex(stockTake.ActionPlaceId)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if !slices.Contains(user.PlaceIds, placeID) {
			c.JSON(403, gin.H{
				"error": "Location access denied",
			})
			return
		}
	}

	stockTake.CreatedBy = user.Username
	data, err := services.CreateStockTakeForm(stockTake)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Create failed"})
		return
	}
	c.JSON(http.StatusCreated, data)
}

// @Summary      Update one stock take form
// @Description  Update one stock take form
// @Tags         Stock Take
// @Accept       json
// @Produce      json
// @Param        request  body      models.StockTakes  true  "List Action Record Request Body"
// @Success      200      {object}  dto.GeneralUpdateResponse
// @Router       /stock-take/update [post]
func UpdateStockTakeApi(c *gin.Context) {
	var stockTake models.StockTakes
	if err := c.ShouldBindJSON(&stockTake); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	if !user.SuperAdmin {
		placeID, err := primitive.ObjectIDFromHex(stockTake.ActionPlaceId)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if !slices.Contains(user.PlaceIds, placeID) {
			c.JSON(403, gin.H{
				"error": "Location access denied",
			})
			return
		}
	}

	data, err := services.UpdateStockTakeForm(&stockTake)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Update failed"})
		return
	}
	c.JSON(http.StatusOK, data)
}

// @Summary      List stock take forms with pagination
// @Description  List stock take forms with pagination
// @Tags         Stock Take
// @Accept       json
// @Produce      json
// @Param        request  body      dto.ListStockTakeDto  true  "List Action Record Request Body"
// @Success      200      {object}  dto.StockTakeResponseList
// @Router       /stock-take/list [post]
func ListPageStockTake(c *gin.Context) {
	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	var query dto.ListStockTakeDto
	if err := c.ShouldBindJSON(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if user.SuperAdmin == true {
		stockTakes, err := services.ListStockTakeForms(&query)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list"})
			return
		}
		c.JSON(http.StatusOK, stockTakes)
	} else {
		allowedPlaceIds := user.PlaceIds

		if len(allowedPlaceIds) == 0 {
			c.JSON(http.StatusForbidden, gin.H{
				"message": "Access denied",
			})
			return
		}

		if len(query.PlaceIds) > 0 {
			for _, id := range query.PlaceIds {
				placeID, err := primitive.ObjectIDFromHex(id)
				if err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Location ID"})
					return
				}
				if !slices.Contains(allowedPlaceIds, placeID) {
					c.JSON(http.StatusForbidden, gin.H{
						"message": "Location access denied",
					})
					return
				}
			}
		} else {
			query.PlaceIds = make([]string, len(user.PlaceIds))
			for i, placeID := range user.PlaceIds {
				query.PlaceIds[i] = placeID.Hex()
			}
		}

		stockTakes, err := services.ListStockTakeForms(&query)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list"})
			return
		}
		c.JSON(http.StatusOK, stockTakes)
	}
}

// @Summary      Get one stock take form by id
// @Description  Get one stock take form by id
// @Tags         Stock Take
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "Stock Take Form ID"
// @Success      200      {object}  dto.GetStockTakeFormWithItemsResponse
// @Router       /stock-take/one/{id} [get]
func GetStockTakeById(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Must have id params!"})
		return
	}
	data, err := services.GetOneStockTakeFormByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get stock take form"})
		return
	}

	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	if !user.SuperAdmin {
		stockTake, ok := data.(gin.H)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get stock take form"})
			return
		}
		actionPlaceID, ok := stockTake["actionPlaceId"].(string)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get stock take form"})
			return
		}
		placeID, err := primitive.ObjectIDFromHex(actionPlaceID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if !slices.Contains(user.PlaceIds, placeID) {
			c.JSON(403, gin.H{
				"error": "Location access denied",
			})
			return
		}
	}
	c.JSON(http.StatusOK, data)
}

// @Summary      Submit stock take item
// @Description  Submit stock take item
// @Tags         Stock Take
// @Accept       json
// @Produce      json
// @Param        request  body      models.StockTakeItems  true  "Stock Take Item Request Body"
// @Success      200      {object}  dto.GeneralCreateResponseBody
// @Router       /stock-take/item-submit [post]
func StockTakeItemSubmit(c *gin.Context) {
	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	if user.SuperAdmin == true {
		var stockTakeItem models.StockTakeItems
		if err := c.ShouldBindJSON(&stockTakeItem); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		data, err := services.StockTakeItemSubmit(&stockTakeItem)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to submit stock take item"})
			return
		}
		c.JSON(http.StatusOK, data)
	} else {
		var stockTakeItem models.StockTakeItems
		if err := c.ShouldBindJSON(&stockTakeItem); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		placeID, placeIDErr := primitive.ObjectIDFromHex(stockTakeItem.PlaceId)
		if placeIDErr != nil || !slices.Contains(user.PlaceIds, placeID) {

			c.JSON(http.StatusForbidden, gin.H{
				"message": "Location access denied",
			})
			return
		}

		data, err := services.StockTakeItemSubmit(&stockTakeItem)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to submit stock take item"})
			return
		}
		c.JSON(http.StatusOK, data)
	}

}

// @Summary      Finish stock take form
// @Description  Finish stock take form
// @Tags         Stock Take
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "Stock Take Form ID"
// @Success      200      {object}  dto.GeneralUpdateResponse
// @Router       /stock-take/finish/{id} [delete]
func FinishStockTake(c *gin.Context) {
	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Must have id params!"})
		return
	}

	oldData, err := services.GetOneStockTakeFormByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get stock take form"})
		return
	}

	oldDataMap, ok := oldData.(gin.H)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get stock take form"})
		return
	}

	status, ok := oldDataMap["status"].(int)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get stock take form status"})
		return
	}

	if status == 1 {
		if user.SuperAdmin == true {
			data, err := services.FinishOrVoidStockTakeForm(id, 2, user.Username)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "This stock take form has been finished"})
				return
			}
			c.JSON(http.StatusOK, data)
			return
		} else {
			placeID, placeIDErr := primitive.ObjectIDFromHex(oldDataMap["actionPlaceId"].(string))
			if placeIDErr != nil || !slices.Contains(user.PlaceIds, placeID) {

				c.JSON(http.StatusForbidden, gin.H{
					"message": "Location access denied",
				})
				return
			}

			data, err := services.FinishOrVoidStockTakeForm(id, 2, user.Username)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "This stock take form has been finished"})
				return
			}
			c.JSON(http.StatusOK, data)
			return
		}
	}

	c.JSON(http.StatusBadRequest, gin.H{"error": "This stock take form has been finished"})
}

// @Summary      Void stock take form
// @Description  Void stock take form
// @Tags         Stock Take
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "Stock Take Form ID"
// @Success      200      {object}  dto.GeneralCreateResponseBody
// @Router       /stock-take/void/{id} [delete]
func VoidStockTake(c *gin.Context) {
	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Must have id params!"})
		return
	}

	oldData, err := services.GetOneStockTakeFormByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get stock take form"})
		return
	}

	oldDataMap, ok := oldData.(gin.H)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get stock take form"})
		return
	}

	status, ok := oldDataMap["status"].(int)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get stock take form status"})
		return
	}

	if status == 1 {
		if user.SuperAdmin == true {
			data, err := services.FinishOrVoidStockTakeForm(id, 0, user.Username)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to void stock take form"})
				return
			}
			c.JSON(http.StatusOK, data)
			return
		} else {
			placeID, placeIDErr := primitive.ObjectIDFromHex(oldDataMap["actionPlaceId"].(string))
			if placeIDErr != nil || !slices.Contains(user.PlaceIds, placeID) {

				c.JSON(http.StatusForbidden, gin.H{
					"message": "Location access denied",
				})
				return
			}

			data, err := services.FinishOrVoidStockTakeForm(id, 0, user.Username)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to void stock take form"})
				return
			}
			c.JSON(http.StatusOK, data)
			return
		}
	}

	c.JSON(http.StatusBadRequest, gin.H{"error": "This stock take form can no longer be voided"})
}

func RegisterStockTakeRoutes(rg *gin.RouterGroup, handle *jwt.GinJWTMiddleware) {
	stockTakeGroup := rg.Group("/stock-take", handle.MiddlewareFunc())
	{
		stockTakeGroup.POST("/create", CreateStockTakeApi)
		stockTakeGroup.POST("/list", ListPageStockTake)
		stockTakeGroup.GET("/one/:id", GetStockTakeById)
		stockTakeGroup.POST("/item-submit", StockTakeItemSubmit)
		stockTakeGroup.DELETE("/finish/:id", FinishStockTake)
		stockTakeGroup.DELETE("/void/:id", VoidStockTake)
		stockTakeGroup.POST("/update", UpdateStockTakeApi)
	}
}
