package models

import (
	"encoding/json"
	"time"
)

type PaymentTransaction struct {
	ID                   int64            `json:"id"`
	PaymentID            int64            `json:"paymentId"`
	GatewayTransactionID *string          `json:"gatewayTransactionId"`
	RequestData          *json.RawMessage `json:"requestData"`
	ResponseData         *json.RawMessage `json:"responseData"`
	Status               string           `json:"status"`
	ErrorMessage         *string          `json:"errorMessage"`
	CreatedAt            time.Time        `json:"createdAt"`
}
