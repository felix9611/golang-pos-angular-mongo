package services

import (
	"context"
	"golang-pos-mongo-backend/backend/config"
	"golang-pos-mongo-backend/backend/dto"
	"golang-pos-mongo-backend/backend/models"
	"net/netip"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func BlacklistLength() (int64, error) {
	collection := config.GetCollection("black_lists")
	filter := bson.M{
		"status": 1,
	}
	count, err := collection.CountDocuments(context.Background(), filter, options.Count())
	if err != nil {
		return 0, err
	}
	return count, nil
}

func IsBlocked(ipAddress string) (bool, error) {
	collection := config.GetCollection("black_lists")

	filter := bson.M{
		"ipAddress": ipAddress,
		"status":    1,
	}

	count, err := collection.CountDocuments(
		context.Background(),
		filter,
		options.Count().SetLimit(1),
	)

	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func CreateBlacklistRecord(blacklist *models.BlackLists) (interface{}, error) {
	collection := config.GetCollection("black_lists")

	if blacklist.IpAddress == "" {
		CreateActionRecord("Blacklists Create", "POST", "Blacklists", blacklist, "Failed")
		return gin.H{"error": "Must have an ip address!"}, nil
	}

	blacklist.IpAddress = strings.TrimSpace(blacklist.IpAddress)
	ip, err := netip.ParseAddr(blacklist.IpAddress)
	if err != nil || (!ip.Is4() && !ip.Is6()) {
		return gin.H{"error": "This ip address invalid!"}, nil
	}

	ipAddress := ip.Unmap().String()

	filter := bson.M{
		"status":    1,
		"ipAddress": ipAddress,
	}

	count, err := collection.CountDocuments(context.Background(), filter)
	if err != nil {
		return gin.H{"error": "Error from get blacklist record!"}, nil
	}

	if count == 0 {
		blacklist.IpAddress = ipAddress

		if blacklist.Status == 0 {
			blacklist.Status = 1
		}

		if blacklist.CreatedAt.IsZero() {
			blacklist.CreatedAt = time.Now()
		}

		if blacklist.UpdatedAt.IsZero() {
			blacklist.UpdatedAt = time.Now()
		}

		result, err := collection.InsertOne(context.Background(), blacklist)
		if err != nil {
			return nil, err
		}
		CreateActionRecord("Blacklist Create", "POST", "Blacklist", blacklist, "Success")
		return result, nil
	} else {
		CreateActionRecord("Blacklist Create", "POST", "Blacklist", blacklist, "Failed")
		return gin.H{"error": "This blacklist record already exists"}, nil
	}
}

func GetOneBlacklistRecord(id string) (interface{}, error) {
	collection := config.GetCollection("black_lists")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err

	}
	filter := bson.M{"_id": objectID}

	var backListRecord models.BlackLists
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = collection.FindOne(ctx, filter).Decode(&backListRecord)
	if err != nil {
		return nil, err
	}

	if backListRecord.Status == 0 {
		return gin.H{"error": "This Blacklist Record is voided!"}, nil
	} else {
		return &backListRecord, nil
	}
}

func VoidBlacklistRecord(id string) (interface{}, error) {
	collection := config.GetCollection("black_lists")
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err

	}
	filter := bson.M{"_id": objectID}

	var backListRecord models.BlackLists
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = collection.FindOne(ctx, filter).Decode(&backListRecord)
	if err != nil {
		return nil, err
	}

	if backListRecord.Status == 0 {
		return gin.H{"error": "This blacklist Record is voided!"}, nil
	} else {
		update := bson.M{
			"$set": bson.M{
				"status":    0,
				"updatedAt": time.Now(),
			},
		}
		_, err := collection.UpdateOne(ctx, filter, update)
		if err != nil {
			return nil, err
		}
		return gin.H{"acknowledged": true}, nil
	}
}

func ListBlacklistRecords(pageDto *dto.BlackListsDto) (interface{}, error) {
	collection := config.GetCollection("black_lists")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if pageDto.Page < 1 {
		pageDto.Page = 1
	}

	if pageDto.Limit < 1 {
		pageDto.Limit = 10
	}

	skip := (pageDto.Page - 1) * pageDto.Limit
	limit := pageDto.Limit

	filter := bson.M{
		"status": 1,
	}

	if pageDto.IpAddress != "" {
		filter["ipAddress"] = bson.M{"$regex": pageDto.IpAddress, "$options": "i"}
	}
	if pageDto.ASN != "" {
		filter["asn"] = bson.M{"$regex": pageDto.ASN, "$options": "i"}
	}
	if pageDto.Name != "" {
		filter["networkProvider"] = bson.M{"$regex": pageDto.Name, "$options": "i"}
	}

	count, errCount := collection.CountDocuments(ctx, filter)
	if errCount != nil {
		return nil, errCount
	}

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: filter}},
		{{Key: "$sort", Value: bson.D{{Key: "createdAt", Value: -1}}}},
		{{Key: "$skip", Value: skip}},
		{{Key: "$limit", Value: limit}},
	}

	cursor, err := collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []models.BlackLists
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	return dto.BlackListsListing{Lists: results, Total: count, Page: int(pageDto.Page), Limit: int(pageDto.Limit)}, nil
}

func UpdateBlackListRecord(updatedData *models.BlackLists) (interface{}, error) {
	collection := config.GetCollection("black_lists")

	filter := bson.M{"_id": updatedData.ID}

	var existingRecord models.BlackLists
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := collection.FindOne(ctx, filter).Decode(&existingRecord)
	if err != nil {
		return nil, err
	}

	if existingRecord.Status == 0 {
		return gin.H{"error": "This Blacklist Record is voided!"}, nil
	} else {
		updatedData.Status = existingRecord.Status
		updatedData.UpdatedAt = time.Now()
		result, err := collection.UpdateOne(ctx, filter, bson.M{"$set": updatedData})
		if err != nil {
			return nil, err
		}
		return result, nil
	}
}
