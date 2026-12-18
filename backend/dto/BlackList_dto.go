package dto

import "golang-pos-mongo-backend/backend/models"

type BlackListsDto struct {
	Page      int64  `json:"page"`
	Limit     int64  `json:"limit"`
	IpAddress string `json:"ipAddress"`
	ASN       string `json:"asn"`
	Name      string `json:"name"`
}

type BlackListsListing struct {
	Lists []models.BlackLists `json:"lists"`
	Total int64               `json:"total"`
	Page  int                 `json:"page"`
	Limit int                 `json:"limit"`
}
