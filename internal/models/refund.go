package models

import (
	"encoding/json"
	"time"
)

type Refund struct {
	ID                   int64            `json:"id"`
	PaymentTransactionID int64            `json:"payment_transaction_id"`
	Amount               int64            `json:"amount"`
	Status               string           `json:"status"`
	Reason               *string          `json:"reason"`
	GatewayRefundID      *string          `json:"gateway_refund_id"`
	RequestData          *json.RawMessage `json:"request_data"`
	ResponseData         *json.RawMessage `json:"response_data"`
	CreatedAt            time.Time        `json:"created_at"`
	UpdatedAt            time.Time        `json:"updated_at"`
}
