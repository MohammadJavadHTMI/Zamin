package models

import (
	"encoding/json"
	"time"
)

type PaymentTransaction struct {
	ID                   int64            `json:"id"`
	PaymentID            int64            `json:"payment_id"`
	GatewayTransactionID *string          `json:"gateway_transaction_id"`
	RequestData          *json.RawMessage `json:"request_data"`
	ResponseData         *json.RawMessage `json:"response_data"`
	Status               string           `json:"status"`
	ErrorMessage         *string          `json:"error_message"`
	CreatedAt            time.Time        `json:"created_at"`
}
