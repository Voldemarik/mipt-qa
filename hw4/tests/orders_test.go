package tests

import (
	"encoding/json"
	"net/http"
	"testing"

	"pizza-api-tests/internal/client"
	"pizza-api-tests/internal/models"

	"github.com/ozontech/allure-go/pkg/allure"
	"github.com/ozontech/allure-go/pkg/framework/provider"
	"github.com/ozontech/allure-go/pkg/framework/runner"
)

func orderData() models.CreateOrderRequest {
	return models.CreateOrderRequest{
		Address: models.Address{
			City:      "Amsterdam",
			Street:    "Damrak",
			House:     "1",
			Apartment: "12",
			Postcode:  "1012",
		},
		Items: []models.Item{
			{
				Name: "Margherita",
				Size: "MEDIUM",
				Qty:  2,
			},
		},
	}
}

func request(t provider.T, method, path string, body any, expected int) []byte {
	t.NewStep(method + " " + path)

	code, data, err := client.SendRequest(method, path, body)
	t.Require().NoError(err)

	t.WithNewAttachment("Response", allure.Text, data)
	t.Require().Equal(expected, code)

	return data
}

func createOrder(t provider.T) models.OrderResponse {
	data := request(t, http.MethodPost, "/orders",
		orderData(), http.StatusCreated)

	var order models.OrderResponse
	t.Require().NoError(json.Unmarshal(data, &order))
	t.Require().NotEmpty(order.ID)

	t.Cleanup(func() {
		request(t, http.MethodDelete,
			"/orders/"+order.ID+"/remove?reason=autotest",
			nil, http.StatusNoContent)
	})

	return order
}

func checkError(t provider.T, data []byte) {
	var response map[string]any

	t.Require().NoError(json.Unmarshal(data, &response))
	t.Require().NotEmpty(response)
}

// -----------------------------------------------------
// Тесты
// -----------------------------------------------------

// Создание заказа
func TestCreateOrder(t *testing.T) {
	runner.Run(t, "Создание заказа", func(t provider.T) {
		t.Description("Проверка создания заказа с валидными данными")
		t.Tags("positive", "POST")

		order := createOrder(t)

		t.Require().Equal("CREATED", order.Status)
		t.Require().Equal(20.0, order.TotalAmount)
		t.Require().Equal("EUR", order.Currency)
		t.Require().Equal("CENTER", order.DeliveryZone)
		t.Require().Equal(orderData().Address, order.Address)
		t.Require().Equal(orderData().Items, order.Items)
		t.Require().Nil(order.CancellationReason)
	})
}

// Получение заказа по ID
func TestGetOrder(t *testing.T) {
	runner.Run(t, "Получение заказа по ID", func(t provider.T) {
		t.Description("Проверка получения ранее созданного заказа")
		t.Tags("positive", "GET")

		created := createOrder(t)

		data := request(t, http.MethodGet,
			"/orders/"+created.ID, nil, http.StatusOK)

		var order models.OrderResponse
		t.Require().NoError(json.Unmarshal(data, &order))
		t.Require().Equal(created, order)
	})
}

// Изменение статуса заказа
func TestChangeOrderStatus(t *testing.T) {
	runner.Run(t, "Изменение статуса заказа", func(t provider.T) {
		t.Description("Проверка перехода CREATED -> PAID")
		t.Tags("positive", "PATCH")

		created := createOrder(t)

		data := request(t, http.MethodPatch,
			"/orders/"+created.ID+"/status",
			models.ChangeStatusRequest{Status: "PAID"},
			http.StatusOK)

		var order models.OrderResponse
		t.Require().NoError(json.Unmarshal(data, &order))
		t.Require().Equal(created.ID, order.ID)
		t.Require().Equal("PAID", order.Status)
		t.Require().Equal(created.TotalAmount, order.TotalAmount)

		data = request(t, http.MethodGet,
			"/orders/"+created.ID, nil, http.StatusOK)

		t.Require().NoError(json.Unmarshal(data, &order))
		t.Require().Equal("PAID", order.Status)
	})
}

// Получение несуществующего заказа
func TestOrderNotFound(t *testing.T) {
	runner.Run(t, "Несуществующий заказ", func(t provider.T) {
		t.Description("Проверка ошибки при запросе неизвестного ID")
		t.Tags("negative", "GET")

		data := request(t, http.MethodGet,
			"/orders/00000000-0000-0000-0000-000000000000",
			nil, http.StatusNotFound)

		checkError(t, data)
	})
}

// Недопустимый переход статуса
func TestInvalidStatusTransition(t *testing.T) {
	runner.Run(t, "Недопустимый переход статуса", func(t provider.T) {
		t.Description("Проверка запрета перехода CREATED -> DELIVERED")
		t.Tags("negative", "PATCH")

		created := createOrder(t)

		data := request(t, http.MethodPatch,
			"/orders/"+created.ID+"/status",
			models.ChangeStatusRequest{Status: "DELIVERED"},
			http.StatusConflict)

		checkError(t, data)

		data = request(t, http.MethodGet,
			"/orders/"+created.ID, nil, http.StatusOK)

		var order models.OrderResponse
		t.Require().NoError(json.Unmarshal(data, &order))
		t.Require().Equal("CREATED", order.Status)
	})
}
