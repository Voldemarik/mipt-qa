package models

type Address struct {
	City      string `json:"city"`
	Street    string `json:"street"`
	House     string `json:"house"`
	Apartment string `json:"apartment"`
	Postcode  string `json:"postcode"`
}

type Item struct {
	Name string `json:"name"`
	Size string `json:"size"`
	Qty  int    `json:"qty"`
}

type CreateOrderRequest struct {
	Address Address `json:"address"`
	Items   []Item  `json:"items"`
}

type OrderResponse struct {
	ID                 string  `json:"id"`
	Address            Address `json:"address"`
	Items              []Item  `json:"items"`
	Status             string  `json:"status"`
	TotalAmount        float64 `json:"totalAmount"`
	Currency           string  `json:"currency"`
	DeliveryZone       string  `json:"deliveryZone"`
	CancellationReason *string `json:"cancellationReason"`
}

type ChangeStatusRequest struct {
	Status string `json:"status"`
}
