package services

import (
	"context"
	"errors"
	"golang-pos-mongo-backend/backend/config"
	"golang-pos-mongo-backend/backend/dto"
	"golang-pos-mongo-backend/backend/models"
	"golang-pos-mongo-backend/backend/tools"
	"os"
	"regexp"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func CreateSysUser(user *models.SysUsers) (interface{}, error) {
	filter := bson.M{"status": 1, "username": user.Username}

	collection := config.GetCollection("sys_users")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	count, err := collection.CountDocuments(ctx, filter)

	if err != nil {
		return nil, err
	}

	if count == 0 {

		preset_password := os.Getenv("PRESET_PASSWORD")
		if preset_password == "" {
			return nil, errors.New("PRESET_PASSWORD is not configured")
		}

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if user.Status == 0 {
			user.Status = 1
		}

		if user.CreatedAt.IsZero() {
			user.CreatedAt = time.Now()
		}

		if user.UpdatedAt.IsZero() {
			user.UpdatedAt = time.Now()
		}

		hashedPwd, err := tools.HashPassword(preset_password)
		if err != nil {
			return nil, err
		}
		user.Password = hashedPwd

		if len(user.Roles) == 0 {
			user.Roles = []primitive.ObjectID{}
		}

		if len(user.PlaceIds) == 0 {
			user.PlaceIds = []primitive.ObjectID{}
		}

		if len(user.DeptIds) == 0 {
			user.DeptIds = []primitive.ObjectID{}
		}

		result, err := collection.InsertOne(ctx, user)
		if err != nil {
			return gin.H{"error": "Failed to create user"}, err
		}

		return result, nil
	} else {
		return gin.H{"error": "User with the same username already exists"}, nil
	}
}

func UpdateSysUserByID(updateData *models.SysUsers) (interface{}, error) {
	collection := config.GetCollection("sys_users")

	filter := bson.M{"_id": updateData.ID, "status": 1}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var checkSysUser models.SysUsers
	err := collection.FindOne(ctx, filter).Decode(&checkSysUser)
	if err != nil {
		return nil, err
	}

	if checkSysUser.Status == 1 {
		updateData.Password = checkSysUser.Password
		updateData.UpdatedAt = time.Now()

		result, err := collection.UpdateOne(ctx, filter, bson.M{"$set": updateData})
		if err != nil {
			return nil, err
		}
		return result, nil
	} else {
		return gin.H{"error": "User is voided"}, nil
	}
}

func InactiveUserByID(id string) (interface{}, error) {
	collection := config.GetCollection("sys_users")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	filter := bson.M{"_id": objectID, "status": 1}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var user models.SysUsers

	err = collection.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		return nil, err
	}

	if user.Status == 1 {
		result, err := collection.UpdateOne(ctx, filter, bson.M{
			"$set": bson.M{
				"status":    0,
				"updatedAt": time.Now(),
			},
		})

		if err != nil {
			return gin.H{"error": "Failed to void user"}, err
		}
		return result, nil
	} else {
		return gin.H{"error": "User is already voided"}, nil
	}
}

func GetOneSysUserById(id string) (interface{}, error) {
	collection := config.GetCollection("sys_users")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	filter := bson.M{"_id": objectID, "status": 1}
	var user models.SysUsers
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = collection.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		return nil, err
	}

	if user.Status == 0 {
		return gin.H{"error": "User is voided"}, nil
	} else {
		user.Password = ""
		return &user, nil
	}
}

func GetUserByUsername(username string) (*models.SysUsers, error) {
	collection := config.GetCollection("sys_users")
	filter := bson.M{"username": username, "status": 1}

	var user models.SysUsers
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := collection.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func GetUserDetailByUsername(username string) (interface{}, error) {
	collection := config.GetCollection("sys_users")
	filter := bson.M{"username": username, "status": 1}

	var user models.SysUsers
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := collection.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		return nil, err
	}

	var roleLists []models.SysRoles
	if user.Roles != nil {
		roleLists, _ = findRoleListByUser(user.Roles)
	}

	var department []models.Department
	if user.DeptIds != nil {
		department, _ = GetDepartmentsByIds(user.DeptIds)
	}

	var locationLists []models.Locations
	if user.PlaceIds != nil {
		locationLists, _ = GetLocationsByIds(user.PlaceIds)
	}

	var loginRecords []models.LoginRecords
	loginRecords, err = GetLoginRecords(user.Username)

	if err != nil {
		return nil, err
	}

	last := gin.H{
		"_id":          user.ID,
		"username":     user.Username,
		"email":        user.Email,
		"avatarBase64": user.AvatarBase64,
		"roles":        user.Roles,
		"roleLists":    roleLists,
		"loginRecords": loginRecords,
		"superAdmin":   user.SuperAdmin,
		"placeIds":     user.PlaceIds,
		"locations":    locationLists,
		"deptIds":      user.DeptIds,
		"departments":  department,
		"manager":      user.Manager,
	}

	return last, nil
}

func UpdateUserPassword(Username string, NewPassword string) (interface{}, error) {
	collection := config.GetCollection("sys_users")

	filter := bson.M{"username": Username, "status": 1}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var user models.SysUsers
	err := collection.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		return nil, err
	}

	if user.Status == 1 {
		hashedPwd, err := tools.HashPassword(NewPassword)
		if err != nil {
			return nil, err
		}
		result, err := collection.UpdateOne(ctx, filter, bson.M{
			"$set": bson.M{
				"password":  hashedPwd,
				"updatedAt": time.Now(),
			},
		})

		if err != nil {
			return nil, err
		}
		return result, nil
	} else {
		return gin.H{"error": "User is voided or deleted"}, nil
	}
}

func SysUserList(pageDto *dto.SysUserPageDto) (interface{}, error) {
	collection := config.GetCollection("sys_users")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	filter := bson.M{"status": 1}

	if pageDto.Page < 1 {
		pageDto.Page = 1
	}

	if pageDto.Limit < 1 {
		pageDto.Limit = 10
	}

	if pageDto.Name != "" {
		filter["username"] = bson.M{"$regex": regexp.QuoteMeta(pageDto.Name), "$options": "i"}
	}

	if len(pageDto.DeptIds) > 0 {
		filter["deptIds"] = bson.M{"$in": pageDto.DeptIds}
	}

	if len(pageDto.PlaceIds) > 0 {
		filter["placeIds"] = bson.M{"$in": pageDto.PlaceIds}
	}

	if len(pageDto.RoleIds) > 0 {
		filter["roles"] = bson.M{"$in": pageDto.RoleIds}
	}

	count, errCount := collection.CountDocuments(ctx, filter)

	if errCount != nil {
		return nil, errCount
	}

	skip := int64((pageDto.Page - 1) * pageDto.Limit)
	limit := int64(pageDto.Limit)

	findOptions := options.Find()
	findOptions.SetProjection(bson.M{"password": 0})
	findOptions.SetSkip(skip)
	findOptions.SetLimit(limit)
	findOptions.SetSort(bson.D{{Key: "createdAt", Value: -1}})

	cursor, err := collection.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, err
	}

	defer cursor.Close(ctx)

	var results []models.SysUsers
	for cursor.Next(ctx) {
		var user models.SysUsers
		if err := cursor.Decode(&user); err != nil {
			return nil, err
		}
		results = append(results, user)
	}

	if err := cursor.Err(); err != nil {
		return nil, err
	}

	return gin.H{"lists": results, "total": count, "page": pageDto.Page, "limit": pageDto.Limit}, nil

}

func UserUpdateAvatar(Username string, PhotoBase string) (interface{}, error) {
	collection := config.GetCollection("sys_users")
	filter := bson.M{"username": Username, "status": 1}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var user models.SysUsers
	err := collection.FindOne(ctx, filter).Decode(&user)
	if err != nil {
		return nil, err
	}

	if user.Status == 1 {
		result, err := collection.UpdateOne(ctx, filter, bson.M{
			"$set": bson.M{
				"avatarBase64": PhotoBase,
				"updatedAt":    time.Now(),
			},
		})

		if err != nil {
			return nil, err
		}
		return result, nil
	} else {
		return gin.H{"error": "This user has been voided! Please contact admin!"}, nil
	}
}
