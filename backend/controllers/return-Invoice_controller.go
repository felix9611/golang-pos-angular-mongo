package controllers

import (
	"golang-pos-mongo-backend/backend/auth"
	"golang-pos-mongo-backend/backend/dto"
	"golang-pos-mongo-backend/backend/services"
	"net/http"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
)

// @Summary      Create one Return Invoice record
// @Description  Create one Return Invoice record
// @Tags         Return Invoice
// @Accept       json
// @Produce      json
// @Param        request  body      dto.CreateReturnInvoiceDto  true  "Code Type Request Body"
// @Success      200      {object}  dto.GeneralCreateResponseBody
// @Router      /return-invoice/create [post]
func CreateReturnInvoice(c *gin.Context) {
	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	var req dto.CreateReturnInvoiceDto
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := services.CreateReturnInvoice(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// @Summary      Get one Return Invoicee record by id
// @Description  Get one Return Invoice record by id
// @Tags         Return Invoice
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "data ID"
// @Success      200      {object}  dto.ReturnInvoiceDetailResponse
// @Router       /return-invoice/one/{id} [get]
func GetReturnInvoiceById(c *gin.Context) {
	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	id := c.Param("id")
	result, err := services.GetReturnInvoiceById(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

// @Summary      List Return Invoice records
// @Description  List Return Invoice records
// @Tags         Return Invoice
// @Accept       json
// @Produce      json
// @Param        request  body      dto.CreateReturnInvoiceDto  true  "Code Type Request Body"
// @Success      200      {object}  dto.GeneralCreateResponseBody
// @Router      /return-invoice/list [post]
func ListReturnInvoice(c *gin.Context) {
	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	var req dto.InvoiceListRequestDto
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := services.ListReturnInvoice(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// @Summary      List Return Invoice records with filter
// @Description  List Return Invoice records with filter
// @Tags         Return Invoice
// @Accept       json
// @Produce      json
// @Param        request  body      dto.CreateReturnInvoiceDto  true  "Code Type Request Body"
// @Success      200      {object}  []dto.ReturnInvoicePureList
// @Router      /return-invoice/filter/list [post]
func ListReturnInvoiceWithFilter(c *gin.Context) {
	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	var req dto.InvoiceListRequestDto
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := services.ListReturnInvoiceWithFilter(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

func RegisterReturnInvoiceRoutes(rg *gin.RouterGroup, handle *jwt.GinJWTMiddleware) {
	returnInvoiceRoutes := rg.Group("/return-invoice", handle.MiddlewareFunc())
	{
		returnInvoiceRoutes.POST("/create", CreateReturnInvoice)
		returnInvoiceRoutes.GET("/one/:id", GetReturnInvoiceById)
		returnInvoiceRoutes.POST("/list", ListReturnInvoice)
		returnInvoiceRoutes.POST("/filter/list", ListReturnInvoiceWithFilter)
	}
}
