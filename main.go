package main

import (
	"encoding/json"
	"net/http"

	"github.com/aaditya_30/Crypto-Exchange/orderbook"
	"github.com/labstack/echo/v4"
)

func main() {
	e := echo.New()
	ex := NewExchange()
	e.POST("/order", ex.handlePlaceOrder)
	e.Start(":3000")

}

type OrderType string

const (
	MarketOrder OrderType = "MARKET"
	LimitOrder  OrderType = "LIMIT"
)

type Market string

const (
	MarketETH Market = "ETH"
)

func NewExchange() *Exchange {
	orderbooks := make(map[Market]*orderbook.Orderbook)
	orderbooks[MarketETH] = orderbook.NewOrderbook()
	return &Exchange{
		orderbooks: orderbooks,
	}
}

type Exchange struct {
	orderbooks map[Market]*orderbook.Orderbook
}

type PlaceOrderRequest struct {
	Type   OrderType //NOTES: limit or market order
	Bid    bool
	Size   float64
	Price  float64
	Market Market
}

func (ex *Exchange) handlePlaceOrder(c echo.Context) error {
	var placeOrderData PlaceOrderRequest
	if err := json.NewDecoder(c.Request().Body).Decode(&placeOrderData); err != nil {
		return err
	}
	market := Market(placeOrderData.Market)

	ob := ex.orderbooks[market]

	order := orderbook.NewOrder(placeOrderData.Bid, placeOrderData.Size)
	ob.PlaceLimitOrder(placeOrderData.Price, order)

	return c.JSON(http.StatusOK, map[string]any{"msg": "Order Placed"})
}
