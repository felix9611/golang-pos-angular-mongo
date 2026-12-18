package auth

import (
	"errors"
	"golang-pos-mongo-backend/backend/dto"
	"golang-pos-mongo-backend/backend/services"
	"golang-pos-mongo-backend/backend/tools"
	"net/netip"
	"os"
	"strings"

	jwt "github.com/appleboy/gin-jwt/v2"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

var InvalidApiAddress = map[netip.Addr]struct{}{
	netip.MustParseAddr("0.0.0.0"):   {},
	netip.MustParseAddr("127.0.0.1"): {},
	netip.MustParseAddr("1.1.1.1"):   {},
	netip.MustParseAddr("1.2.3.4"):   {},
	netip.MustParseAddr("::1"):       {},
	netip.MustParseAddr("::"):        {},
}

func IsInvalidIP(ipStr string) bool {
	addr, err := netip.ParseAddr(ipStr)
	if err != nil {
		return true
	}
	addr = addr.Unmap()

	_, exists := InvalidApiAddress[addr]
	return exists
}

type AuthUser struct {
	Username   string               `json:"username"`
	RoleIds    []primitive.ObjectID `json:"roleIds"`
	PlaceIds   []primitive.ObjectID `json:"placeIds"`
	DeptIds    []primitive.ObjectID `json:"deptIds"`
	SuperAdmin bool                 `json:"superAdmin"`
	Manager    bool                 `json:"manager"`
	ID         primitive.ObjectID   `json:"id"`
}

func AuthPayloadFunc() func(data interface{}) jwt.MapClaims {
	return func(data interface{}) jwt.MapClaims {
		if v, ok := data.(*AuthUser); ok {
			return jwt.MapClaims{
				"username":   v.Username,
				"roleIds":    v.RoleIds,
				"placeIds":   v.PlaceIds,
				"deptIds":    v.DeptIds,
				"superAdmin": v.SuperAdmin,
				"manager":    v.Manager,
				"id":         v.ID,
			}
		}
		return jwt.MapClaims{}
	}
}

func AuthIdentityHandler() func(c *gin.Context) interface{} {
	return func(c *gin.Context) interface{} {
		claims := jwt.ExtractClaims(c)
		username, ok := claims[identityKey].(string)
		if !ok {
			return nil // Unauthorized
		}
		return &AuthUser{
			Username: username,
		}
	}
}

func AuthUnauthorized() func(c *gin.Context, code int, message string) {
	return func(c *gin.Context, code int, message string) {
		c.JSON(code, gin.H{
			"code":    code,
			"message": message,
		})
	}
}

func LoginAuthenticator() func(c *gin.Context) (interface{}, error) {
	return func(c *gin.Context) (interface{}, error) {
		var loginVals dto.Login
		if err := c.ShouldBind(&loginVals); err != nil {
			return "", err
		}

		ipAddress := loginVals.IpAddress
		rayId := ""
		if os.Getenv("PROD") == "YES" {
			ipAddress = c.GetHeader("CF-Connecting-IP")
			rayId = c.GetHeader("CF-Ray")
		}

		ip := strings.TrimSpace(ipAddress)
		addr, err := netip.ParseAddr(ip)

		if err != nil {
			return nil, errors.New("invalid IP address")
		}

		addr = addr.Unmap()

		blockedIpAddress := false

		count, countError := services.BlacklistLength()
		if countError != nil {
			return nil, errors.New("Counting Error!")
		}

		if count > 0 {
			blockedIpAddress, err = services.IsBlocked(addr.String())
			if err != nil {
				return nil, errors.New("invalid IP address")
			}
		}

		//_, invalid := InvalidApiAddress[addr]

		if blockedIpAddress ||
			addr.IsUnspecified() ||
			addr.IsLoopback() ||
			addr.IsMulticast() ||
			addr.IsLinkLocalUnicast() ||
			addr.Zone() != "" {

			return nil, errors.New("IP address is not allowed")
		}

		userID := loginVals.Username
		password := loginVals.Password

		if userID == "" || password == "" {
			return nil, jwt.ErrMissingLoginValues
		}

		hashedPassword := tools.HashPassword(password, tools.Salt)
		user, err := services.GetUserByUsername(userID)
		if err != nil || user.Status != 1 {
			return nil, jwt.ErrFailedAuthentication
		}

		if user.Password != hashedPassword {
			services.AddLoginRecord(user.Username, ipAddress, "failed", rayId)
			return nil, jwt.ErrFailedAuthentication
		} else {
			services.AddLoginRecord(user.Username, ipAddress, "success", rayId)
			return &AuthUser{
				Username:   user.Username,
				RoleIds:    user.Roles,
				PlaceIds:   user.PlaceIds,
				DeptIds:    user.DeptIds,
				SuperAdmin: user.SuperAdmin,
				Manager:    user.Manager,
				ID:         *user.ID,
			}, nil
		}
	}
}

func Authorizator() func(data interface{}, c *gin.Context) bool {
	return func(data interface{}, c *gin.Context) bool {
		v := data.(*AuthUser)
		user, err := services.GetUserByUsername(v.Username) // 🔁
		if err != nil || user.Status != 1 {
			return false
		}
		return true
	}
}
