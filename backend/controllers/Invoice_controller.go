package controllers

import (
	"golang-pos-mongo-backend/backend/auth"
	"golang-pos-mongo-backend/backend/dto"
	"golang-pos-mongo-backend/backend/services"
	"net/http"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
)

// @Summary      Create one Invoice record
// @Description  Create one Invoice record
// @Tags         Invoice
// @Accept       json
// @Produce      json
// @Param        request  body      dto.InvoiceDto  true  "Invoice Request Body"
// @Success      200      {object}  dto.GeneralCreateResponseBody
// @Router      /invoice/create [post]
func CreateInvoice(c *gin.Context) {
	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	var req dto.InvoiceDto
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := services.CreateInvoice(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// @Summary      List Invoice With Filter
// @Description  List Invoice With Filter
// @Tags         Invoice
// @Accept       json
// @Produce      json
// @Param        request  body      dto.ListInvoiceRequestDto  true  "List Code Type Request Body"
// @Success      200      {object}  []dto.InvoicePureBody
// @Router       /invoice/filter/list [post]
func ListInvoiceWithFilter(c *gin.Context) {
	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	var req dto.ListInvoiceRequestDto
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := services.ListInvoicesWithFilter(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// @Summary      List Invoice
// @Description  List Invoice
// @Tags         Invoice
// @Accept       json
// @Produce      json
// @Param        request  body      dto.ListInvoiceRequestDto  true  "List Code Type Request Body"
// @Success      200      {object}  dto.ListInvoices
// @Router       /invoice/list [post]
func ListInvoice(c *gin.Context) {
	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	var req dto.ListInvoiceRequestDto
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := services.ListInvoices(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

// @Summary      Get one Invoice record by id
// @Description  Get one Invoice record by id
// @Tags         Invoice
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "Invoice ID"
// @Success      200      {object}  dto.InvoiceBody
// @Router       /invoice/one/{id} [get]
func GetInvoiceById(c *gin.Context) {
	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	id := c.Param("id")
	result, err := services.GetOneInvoiceDetailById(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

// @Summary      Get one Invoice record by number
// @Description  Get one Invoice record by number
// @Tags         Invoice
// @Accept       json
// @Produce      json
// @Param        number   path      string  true  "Invoice Number"
// @Success      200      {object}  dto.InvoiceBody
// @Router       /invoice/number/{number} [get]
func GetInvoiceByNo(c *gin.Context) {
	value, _ := c.Get(identityKey)
	user, ok := value.(*auth.AuthUser)
	if !ok || user == nil {
		c.JSON(401, gin.H{"error": "Invalid user"})
		return
	}

	id := c.Param("number")
	result, err := services.GetOneInvoiceDetailByInvNo(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result)
}

// @Summary      Void one Invoice record by id
// @Description  Void one Invoice record by id
// @Tags         Invoice
// @Accept       json
// @Produce      json
// @Param        id   path      string  true  "Invoicen ID"
// @Success      200      {object}  dto.GeneralUpdateInactiveResponseBody
// @Router       /base/location/void/{id} [delete]
func VoidInvoiceByID(c *gin.Context) {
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
		result, err := services.VoidOneInvoice(id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to void invoice"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "Void Invoice successfully", "id": id, "data": result})
	}
}

func RegisterInvoiceRoutes(rg *gin.RouterGroup, handle *jwt.GinJWTMiddleware) {
	invoiceGroup := rg.Group("/invoice", handle.MiddlewareFunc())
	{
		invoiceGroup.POST("/create", CreateInvoice)
		invoiceGroup.POST("/list", ListInvoice)
		invoiceGroup.GET("/one/:id", GetInvoiceById)
		invoiceGroup.DELETE("/void/:id", VoidInvoiceByID)
		invoiceGroup.GET("/number/:number", GetInvoiceByNo)
		invoiceGroup.POST("/filter/list", ListInvoiceWithFilter)
	}
}
