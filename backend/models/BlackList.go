package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type BlackLists struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"_id"`
	IpAddress       string             `bson:"ipAddress" json:"ipAddress"   binding:"required,ipv4"`
	UserAgent       string             `bson:"userAgent" json:"userAgent"`
	Reason          string             `bson:"reason" json:"reason"  binding:"required"`
	ASN             string             `bson:"asn" json:"asn"`
	NetworkProvider string             `bson:"networkProvider" json:"networkProvider"`
	EvidenceRef     string             `bson:"evidenceRef" json:"evidenceRef"`
	Location        string             `bson:"location"  json:"location"`
	Remark          string             `bson:"remark" json:"remark"`
	Status          int                `bson:"status" json:"status"`
	CreatedAt       time.Time          `bson:"createdAt,omitempty" json:"createdAt"`
	UpdatedAt       time.Time          `bson:"updatedAt,omitempty" json:"updatedAt"`
}
