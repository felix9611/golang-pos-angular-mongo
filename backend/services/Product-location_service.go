package services

import (
	"context"
	"errors"
	"golang-pos-mongo-backend/backend/config"
	"golang-pos-mongo-backend/backend/dto"
	"golang-pos-mongo-backend/backend/models"
	"golang-pos-mongo-backend/backend/tools"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func GetProductLocationsCollection() *mongo.Collection {
	return config.GetCollection("product_location")
}

func ProductLocationListWithFilter(req dto.ListProductLocationtRequestDto) ([]dto.ProductLocationPureList, error) {
	collection := GetProductLocationsCollection()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filters := bson.M{}

	if len(req.LocationIds) > 0 {
		filters["locationId"] = bson.M{"$in": req.LocationIds}
	}

	if req.ProductCode != "" {
		filters["productCode"] = req.ProductCode
	}

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: filters}},

		// lookup product
		{{
			Key: "$lookup", Value: bson.D{
				{Key: "from", Value: "product_lists"},
				{Key: "let", Value: bson.D{
					{Key: "productIdStr", Value: bson.D{
						{Key: "$convert", Value: bson.D{
							{Key: "input", Value: "$productId"},
							{Key: "to", Value: "objectId"},
							{Key: "onError", Value: nil},
							{Key: "onNull", Value: nil},
						}},
					}},
				}},
				{Key: "pipeline", Value: mongo.Pipeline{
					{{Key: "$match", Value: bson.D{
						{Key: "$expr", Value: bson.D{
							{Key: "$eq", Value: bson.A{"$_id", "$$productIdStr"}},
						}},
					}}},
				}},
				{Key: "as", Value: "product"},
			},
		}},
		// lookup location
		{{
			Key: "$lookup", Value: bson.D{
				{Key: "from", Value: "locations"},
				{Key: "let", Value: bson.D{
					{Key: "locationIdStr", Value: bson.D{
						{Key: "$convert", Value: bson.D{
							{Key: "input", Value: "$locationId"},
							{Key: "to", Value: "objectId"},
							{Key: "onError", Value: nil},
							{Key: "onNull", Value: nil},
						}},
					}},
				}},
				{Key: "pipeline", Value: mongo.Pipeline{
					{{Key: "$match", Value: bson.D{
						{Key: "$expr", Value: bson.D{
							{Key: "$eq", Value: bson.A{"$_id", "$$locationIdStr"}},
						}},
					}}},
				}},
				{Key: "as", Value: "location"},
			}}},
		// unwind
		{{Key: "$unwind", Value: bson.D{bson.E{Key: "path", Value: "$product"}, bson.E{Key: "preserveNullAndEmptyArrays", Value: true}}}},
		{{Key: "$unwind", Value: bson.D{bson.E{Key: "path", Value: "$location"}, bson.E{Key: "preserveNullAndEmptyArrays", Value: true}}}},
	}

	cursor, err := collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var FinalResults []bson.M
	if err := cursor.All(ctx, &FinalResults); err != nil {
		return nil, err
	}

	LastResults := make([]dto.ProductLocationPureList, 0, len(FinalResults))

	for _, item := range FinalResults {
		resultData, err := bson.Marshal(item)
		if err != nil {
			return nil, err
		}

		var productLocationDetails dto.ProductLocationPureList
		if err := bson.Unmarshal(resultData, &productLocationDetails); err != nil {
			return nil, err
		}

		productLocationDetails.ProductCode, _ = tools.GetNestedValue(item, "product", "productCode").(string)
		productLocationDetails.ProductName, _ = tools.GetNestedValue(item, "product", "productName").(string)
		productLocationDetails.ItemCode, _ = tools.GetNestedValue(item, "product", "itemCode").(string)
		productLocationDetails.BrandCode, _ = tools.GetNestedValue(item, "product", "brandCode").(string)
		productLocationDetails.BrandName, _ = tools.GetNestedValue(item, "product", "brandName").(string)
		productLocationDetails.CostPrice, _ = tools.GetFloat64(item, "product", "costPrice").(float64)
		productLocationDetails.RetailPrice, _ = tools.GetFloat64(item, "product", "retailPrice").(float64)
		productLocationDetails.Unit, _ = tools.GetNestedValue(item, "product", "unit").(string)
		productLocationDetails.PlaceCode, _ = tools.GetNestedValue(item, "location", "placeCode").(string)
		productLocationDetails.PlaceName, _ = tools.GetNestedValue(item, "location", "placeName").(string)

		LastResults = append(LastResults, productLocationDetails)
	}

	return LastResults, nil
}

func ProductLocationList(req dto.ListProductLocationtRequestDto) (interface{}, error) {
	collection := GetProductLocationsCollection()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filters := bson.M{}

	if len(req.LocationIds) > 0 {
		filters["locationId"] = bson.M{"$in": req.LocationIds}
	}

	if req.ProductCode != "" {
		filters["productCode"] = req.ProductCode
	}

	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 {
		req.Limit = 10
	}

	skip := int64((req.Page - 1) * req.Limit)
	limit := int64(req.Limit)

	pipeline := mongo.Pipeline{
		{{Key: "$match", Value: filters}},

		// lookup product
		{{
			Key: "$lookup", Value: bson.D{
				{Key: "from", Value: "product_lists"},
				{Key: "let", Value: bson.D{
					{Key: "productIdStr", Value: bson.D{
						{Key: "$convert", Value: bson.D{
							{Key: "input", Value: "$productId"},
							{Key: "to", Value: "objectId"},
							{Key: "onError", Value: nil},
							{Key: "onNull", Value: nil},
						}},
					}},
				}},
				{Key: "pipeline", Value: mongo.Pipeline{
					{{Key: "$match", Value: bson.D{
						{Key: "$expr", Value: bson.D{
							{Key: "$eq", Value: bson.A{"$_id", "$$productIdStr"}},
						}},
					}}},
				}},
				{Key: "as", Value: "product"},
			},
		}},
		// lookup location
		{{
			Key: "$lookup", Value: bson.D{
				{Key: "from", Value: "locations"},
				{Key: "let", Value: bson.D{
					{Key: "locationIdStr", Value: bson.D{
						{Key: "$convert", Value: bson.D{
							{Key: "input", Value: "$locationId"},
							{Key: "to", Value: "objectId"},
							{Key: "onError", Value: nil},
							{Key: "onNull", Value: nil},
						}},
					}},
				}},
				{Key: "pipeline", Value: mongo.Pipeline{
					{{Key: "$match", Value: bson.D{
						{Key: "$expr", Value: bson.D{
							{Key: "$eq", Value: bson.A{"$_id", "$$locationIdStr"}},
						}},
					}}},
				}},
				{Key: "as", Value: "location"},
			}}},
		// unwind
		{{Key: "$unwind", Value: bson.D{bson.E{Key: "path", Value: "$product"}, bson.E{Key: "preserveNullAndEmptyArrays", Value: true}}}},
		{{Key: "$unwind", Value: bson.D{bson.E{Key: "path", Value: "$location"}, bson.E{Key: "preserveNullAndEmptyArrays", Value: true}}}},

		{{Key: "$skip", Value: skip}},
		{{Key: "$limit", Value: limit}},
	}

	cursor, err := collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	count, errCount := collection.CountDocuments(ctx, filters)
	if errCount != nil {
		return nil, errCount
	}

	var results []dto.ProductLocationLists
	if err := cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	return dto.ListProductLocationts{Lists: results, Total: count, Page: req.Page, Limit: req.Limit}, nil
}

func StockIn(entryData dto.StockInOutProductLocationDto) (interface{}, error) {
	productInfo, err := GetOneProductItemByID(entryData.ProductId)
	if err != nil || productInfo == nil {
		return gin.H{"error": "Product not found!", "status": false}, err
	}

	locationInfo, err := GetOneLocationById(entryData.LocationId)
	if err != nil || locationInfo == nil {
		return gin.H{"error": "Location not found!", "status": false}, err
	}

	collection := GetProductLocationsCollection()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{
		"productId":  entryData.ProductId,
		"locationId": entryData.LocationId,
	}

	var existingProductLocation models.ProductLocations
	err = collection.FindOne(ctx, filter).Decode(&existingProductLocation)

	productDetail, ok := productInfo.(*models.ProductLists)
	if !ok || productDetail == nil {
		return nil, errors.New("Invalid product data!")
	}

	if err != nil {
		if err == mongo.ErrNoDocuments {

			productLocation := models.ProductLocations{
				ProductId:  entryData.ProductId,
				LocationId: entryData.LocationId,
				Qty:        entryData.Qty,
				TotalPrice: productDetail.RetailPrice * entryData.Qty,
				TotalCost:  productDetail.CostPrice * entryData.Qty,
			}

			if _, err := collection.InsertOne(ctx, productLocation); err != nil {
				return gin.H{"error": "Failed to create new product location record!", "status": false}, err
			}

			insertRecord := dto.InsertInvRecordDto{
				ProductId: entryData.ProductId,
				LocFrom:   "",
				LocTo:     entryData.LocationId,
				Qty:       entryData.Qty,
				Cost:      productDetail.CostPrice * entryData.Qty,
			}

			if _, err = InsertInventoryRecord(insertRecord); err != nil {
				return gin.H{"error": "Failed to create new inventory record!", "status": false}, err
			}

			CreateActionRecord("Product Location Record Create", "POST", "Product Location", productLocation, "Success")
			return gin.H{"message": "Product location record created successfully!", "status": true}, nil
		}

		return gin.H{"error": "Database query failed!", "status": false}, err
	}

	newQty := existingProductLocation.Qty + entryData.Qty
	newTotalPrice := existingProductLocation.TotalPrice + (productDetail.RetailPrice * entryData.Qty)
	newTotalCost := existingProductLocation.TotalCost + (productDetail.CostPrice * entryData.Qty)

	updateData := bson.M{
		"$set": bson.M{
			"qty":        newQty,
			"totalPrice": newTotalPrice,
			"totalCost":  newTotalCost,
		},
	}

	if _, err = collection.UpdateOne(ctx, filter, updateData); err != nil {
		return gin.H{"error": "Failed to update product location record!", "status": false}, err
	}

	insertRecord := dto.InsertInvRecordDto{
		ProductId: entryData.ProductId,
		LocFrom:   "",
		LocTo:     entryData.LocationId,
		Qty:       entryData.Qty,
		Cost:      productDetail.CostPrice * entryData.Qty,
	}

	if _, err = InsertInventoryRecord(insertRecord); err != nil {
		return gin.H{"error": "Failed to create new inventory record!", "status": false}, err
	}

	CreateActionRecord("Product Location Record Update", "PUT", "Product Location", existingProductLocation, "Success")

	return gin.H{"message": "Product location record updated successfully!", "status": true}, nil
}

func StockMove(entryData dto.StockMoveProductLocationDto) (interface{}, error) {
	productInfo, err := GetOneProductItemByID(entryData.ProductId)
	if err != nil {
		return nil, err
	}

	locationFromInfo, err := GetOneLocationById(entryData.FromLocationId)
	if err != nil {
		return nil, err
	}

	locationFToInfo, err := GetOneLocationById(entryData.ToLocationId)
	if err != nil {
		return nil, err
	}

	if productInfo == nil || locationFromInfo == nil || locationFToInfo == nil {
		return gin.H{"error": "Product or Location not found!", "status": false}, err
	}

	collection := GetProductLocationsCollection()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	fromFilter := bson.M{"productId": entryData.ProductId, "locationId": entryData.FromLocationId}
	toFilter := bson.M{"productId": entryData.ProductId, "locationId": entryData.ToLocationId}

	var fromProductLocation models.ProductLocations
	var toProductLocation models.ProductLocations

	err = collection.FindOne(ctx, fromFilter).Decode(&fromProductLocation)
	if err != nil {
		return gin.H{"error": "Product location not found!", "status": false}, err
	}

	if fromProductLocation.Qty < entryData.Qty {
		return gin.H{"error": "Oooops! No any data matched", "status": false}, err
	}

	productDetail, ok := productInfo.(*models.ProductLists)
	if !ok || productDetail == nil {
		return nil, errors.New("Invalid product data!")
	}

	err = collection.FindOne(ctx, toFilter).Decode(&toProductLocation)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			newQty := fromProductLocation.Qty - entryData.Qty
			newTotalPrice := fromProductLocation.TotalPrice - (productDetail.RetailPrice * entryData.Qty)
			newTotalCost := fromProductLocation.TotalCost - (productDetail.CostPrice * entryData.Qty)

			updateData := bson.M{
				"$set": bson.M{
					"qty":        newQty,
					"totalPrice": newTotalPrice,
					"totalCost":  newTotalCost,
				},
			}

			if _, err = collection.UpdateOne(ctx, fromFilter, updateData); err != nil {
				return gin.H{"error": "Failed to update product location record!", "status": false}, err
			}

			productLocation := models.ProductLocations{
				ProductId:  entryData.ProductId,
				LocationId: entryData.ToLocationId,
				Qty:        entryData.Qty,
				TotalPrice: productDetail.RetailPrice * entryData.Qty,
				TotalCost:  productDetail.CostPrice * entryData.Qty,
			}

			if _, err := collection.InsertOne(ctx, productLocation); err != nil {
				return gin.H{"error": "Failed to create new product location record!", "status": false}, err
			}

			recordQtys := 0 - entryData.Qty
			insertRecord := dto.InsertInvRecordDto{
				ProductId: entryData.ProductId,
				LocFrom:   entryData.FromLocationId,
				LocTo:     entryData.ToLocationId,
				Qty:       recordQtys,
				Cost:      productDetail.CostPrice * entryData.Qty,
			}

			if _, err = InsertInventoryRecord(insertRecord); err != nil {
				return gin.H{"error": "Failed to create new inventory record!", "status": false}, err
			}

			CreateActionRecord("Product Location Record Create", "POST", "Product Location", productLocation, "Success")
			return gin.H{"message": "Product location record created successfully!", "status": true}, nil
		}
		return nil, err
	}

	newQty := fromProductLocation.Qty - entryData.Qty
	newTotalPrice := fromProductLocation.TotalPrice - (productDetail.RetailPrice * entryData.Qty)
	newTotalCost := fromProductLocation.TotalCost - (productDetail.CostPrice * entryData.Qty)

	updateData := bson.M{
		"$set": bson.M{
			"qty":        newQty,
			"totalPrice": newTotalPrice,
			"totalCost":  newTotalCost,
		},
	}

	if _, err = collection.UpdateOne(ctx, fromFilter, updateData); err != nil {
		return gin.H{"error": "Failed to update product location record!", "status": false}, err
	}

	newPlaceQty := toProductLocation.Qty + entryData.Qty
	newPlaceTotalPrice := toProductLocation.TotalPrice + (productDetail.RetailPrice * entryData.Qty)
	newPlaceTotalCost := toProductLocation.TotalCost + (productDetail.CostPrice * entryData.Qty)

	updateNewData := bson.M{
		"$set": bson.M{
			"qty":        newPlaceQty,
			"totalPrice": newPlaceTotalPrice,
			"totalCost":  newPlaceTotalCost,
		},
	}

	if _, err = collection.UpdateOne(ctx, toFilter, updateNewData); err != nil {
		return gin.H{"error": "Failed to update product location record!", "status": false}, err
	}

	recordQtys := 0 - entryData.Qty
	insertRecord := dto.InsertInvRecordDto{
		ProductId: entryData.ProductId,
		LocFrom:   entryData.FromLocationId,
		LocTo:     entryData.ToLocationId,
		Qty:       recordQtys,
		Cost:      productDetail.CostPrice * entryData.Qty,
	}

	if _, err = InsertInventoryRecord(insertRecord); err != nil {
		return gin.H{"error": "Failed to create new inventory record!", "status": false}, err
	}

	CreateActionRecord("Product Location Record Update", "PUT", "Product Location", toProductLocation, "Success")

	return gin.H{"message": "Product location record updated successfully!", "status": true}, nil
}

func StockOut(entryData dto.StockInOutProductLocationDto) (interface{}, error) {
	productInfo, err := GetOneProductItemByID(entryData.ProductId)
	if err != nil || productInfo == nil {
		return gin.H{"error": "Product not found!", "status": false}, err
	}

	locationInfo, err := GetOneLocationById(entryData.LocationId)
	if err != nil || locationInfo == nil {
		return gin.H{"error": "Location not found!", "status": false}, err
	}

	if productInfo == nil || locationInfo == nil {
		return gin.H{"error": "Invalid data!", "status": false}, err
	}

	collection := GetProductLocationsCollection()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	fromFilter := bson.M{"productId": entryData.ProductId, "locationId": entryData.LocationId}

	var fromProductLocation models.ProductLocations
	err = collection.FindOne(ctx, fromFilter).Decode(&fromProductLocation)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("Product location record not found!")
		}
		return gin.H{"error": "Database query failed!", "status": false}, err
	}

	if fromProductLocation.Qty < entryData.Qty {
		return gin.H{"error": "Insufficient stock!", "status": false}, err
	}

	productDetail, ok := productInfo.(*models.ProductLists)
	if !ok || productDetail == nil {
		return gin.H{"error": "Invalid product data!", "status": false}, err
	}

	newQty := fromProductLocation.Qty - entryData.Qty
	newTotalPrice := fromProductLocation.TotalPrice - (productDetail.RetailPrice * entryData.Qty)
	newTotalCost := fromProductLocation.TotalCost - (productDetail.CostPrice * entryData.Qty)

	updateData := bson.M{
		"$set": bson.M{
			"qty":        newQty,
			"totalPrice": newTotalPrice,
			"totalCost":  newTotalCost,
		},
	}

	if _, err = collection.UpdateOne(ctx, fromFilter, updateData); err != nil {
		return gin.H{"error": "Failed to update product location record!", "status": false}, err
	}

	recordQtys := 0 - entryData.Qty
	insertRecord := dto.InsertInvRecordDto{
		ProductId: entryData.ProductId,
		LocFrom:   entryData.LocationId,
		LocTo:     "",
		Qty:       recordQtys,
		Cost:      productDetail.CostPrice * entryData.Qty,
	}

	if _, err = InsertInventoryRecord(insertRecord); err != nil {
		return gin.H{"error": "Failed to create new inventory record!", "status": false}, err
	}

	CreateActionRecord("Product Location Record Update", "PUT", "Product Location", fromProductLocation, "Success")

	return gin.H{"message": "Product location record updated successfully!", "status": true}, nil

}

func CheckProductAndLocation(req dto.CheckProductAndLocationDto) (dto.CheckProductAndLocationResponse, error) {
	collection := GetProductLocationsCollection()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{"productId": req.ProductId, "locationId": req.LocationId}

	var toProductLocation models.ProductLocations
	err := collection.FindOne(ctx, filter).Decode(&toProductLocation)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return dto.CheckProductAndLocationResponse{Status: false, Data: models.ProductLocations{}}, err
		}

		return dto.CheckProductAndLocationResponse{Status: false, Data: models.ProductLocations{}}, err
	}

	return dto.CheckProductAndLocationResponse{Status: true, Data: toProductLocation}, nil

}
