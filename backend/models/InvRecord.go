package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type InventoryRecords struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"_id"`
	ProductId string             `bson:"ProductId" json:"ProductId"`
	LocFrom   string             `bson:"locFrom" json:"locFrom"`
	LocTo     string             `bson:"locTo" json:"locTo"`
	Qty       float64            `bson:"qty" json:"qty"`
	Cost      float64            `bson:"cost" json:"cost"`
	CreatedAt time.Time          `bson:"createdAt" json:"createdAt"`
}
