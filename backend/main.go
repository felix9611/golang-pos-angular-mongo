package main

import (
	"golang-pos-mongo-backend/backend/auth"
	"golang-pos-mongo-backend/backend/config"
	"golang-pos-mongo-backend/backend/controllers"
	"log"
	"os"
	"time"

	_ "golang-pos-mongo-backend/backend/docs"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

// @title           POS System API
// @version         2.0
// @description     This is an API server for POS System system.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@example.com

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:6500
func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning： Not found .env file")
	}

	router := gin.Default()

	frontend_path := os.Getenv("ALLOW_FRONTEND")
	if frontend_path == "" {
		log.Fatal("ALLOW_FRONTEND is required")
	}

	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{frontend_path},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Requested-With", "Cache-Control"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	config.ConnectDatabase()

	authServiceMiddleware, errAuthService := jwt.New(auth.InitAuthParams())
	if errAuthService != nil {
		panic("JWT Middleware initialization failed: " + errAuthService.Error())
	}

	// router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := router.Group("/")
	controllers.RegisterDepartmentRoutes(api, authServiceMiddleware)
	controllers.RegisterSysUserRoutes(api, authServiceMiddleware)
	controllers.RegisterAuthRoute(api, authServiceMiddleware)
	controllers.RegisterSysRoleRoutes(api, authServiceMiddleware)
	controllers.RegisterVendorRoutes(api, authServiceMiddleware)
	controllers.RegisterLocationRoutes(api, authServiceMiddleware)
	controllers.RegisterCodeTypeRoutes(api, authServiceMiddleware)
	controllers.RegisterTaxInformationRoutes(api, authServiceMiddleware)
	controllers.RegisterProductTypeRoutes(api, authServiceMiddleware)
	controllers.RegisterInvRecordRoutes(api, authServiceMiddleware)
	controllers.RegisterProductListRoutes(api, authServiceMiddleware)
	controllers.RegisterStockTakeRoutes(api, authServiceMiddleware)
	controllers.RegisterActionRecordsRoutes(api, authServiceMiddleware)
	controllers.RegisterSysMenuRoutes(api, authServiceMiddleware)
	controllers.RegisterExcelFieldMatchRoutes(api, authServiceMiddleware)
	controllers.RegisterMemberClassRoutes(api, authServiceMiddleware)
	controllers.RegisterMemberListRoutes(api, authServiceMiddleware)
	controllers.RegisterInventoryRoutes(api, authServiceMiddleware)
	controllers.RegisterInvoiceRoutes(api, authServiceMiddleware)
	controllers.RegisterReturnInvoiceRoutes(api, authServiceMiddleware)
	controllers.RegisterQueryRoutes(api, authServiceMiddleware)
	controllers.RegisterTaskBoardsRoutes(api, authServiceMiddleware)
	controllers.RegisterBlacklistRoutes(api, authServiceMiddleware)

	port := os.Getenv("PORT")
	if port == "" {
		log.Fatal("PORT is required")
	}

	router.Run(port)
}
