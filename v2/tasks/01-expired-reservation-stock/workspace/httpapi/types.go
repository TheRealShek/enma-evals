package httpapi

import "evaltask/model"

type createItemRequest struct {
	SKU              string `json:"sku"`
	Name             string `json:"name"`
	OnHand           int    `json:"on_hand"`
	ReorderThreshold int    `json:"reorder_threshold"`
}

type restockRequest struct {
	Delta int `json:"delta"`
}

type createReservationRequest struct {
	SKU        string `json:"sku"`
	OrderID    string `json:"order_id"`
	Quantity   int    `json:"quantity"`
	TTLSeconds int64  `json:"ttl_seconds"`
}

type itemsResponse struct {
	Items []model.Item `json:"items"`
	Count int          `json:"count"`
}

type lowStockResponse struct {
	Items []model.Availability `json:"items"`
	Count int                  `json:"count"`
}

type reservationsResponse struct {
	Reservations []model.Reservation `json:"reservations"`
	Count        int                 `json:"count"`
}

type auditResponse struct {
	Entries []model.AuditEntry `json:"entries"`
	Count   int                `json:"count"`
}

type healthResponse struct {
	Status  string `json:"status"`
	Service string `json:"service"`
}

type errorResponse struct {
	Error string `json:"error"`
}
