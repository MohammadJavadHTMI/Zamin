package models

import (
	"encoding/json"
	"time"
)

type Refund struct {
	ID                   int64            `json:"id"`
	PaymentTransactionID int64            `json:"paymentTransactionId"`
	Amount               int64            `json:"amount"`
	Status               string           `json:"status"`
	Reason               *string          `json:"reason"`
	GatewayRefundID      *string          `json:"gatewayRefundId"`
	RequestData          *json.RawMessage `json:"requestData"`
	ResponseData         *json.RawMessage `json:"responseData"`
	CreatedAt            time.Time        `json:"createdAt"`
	UpdatedAt            time.Time        `json:"updatedAt"`
}
