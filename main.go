package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/aaditya_30/Crypto-Exchange/orderbook"
	"github.com/labstack/echo/v4"
)

func main() {
	e := echo.New()

	e.HTTPErrorHandler = httpErrorHandler

	ex := NewExchange()

	e.GET("/book/:market", ex.handleGetMarket)
	e.POST("/order", ex.handlePlaceOrder)
	e.DELETE("/order/:id", ex.cancelOrder)

	e.Start(":3000")

}

func httpErrorHandler(err error, c echo.Context) {
	fmt.Println(err)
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

type Order struct {
	ID        int64
	Price     float64
	Size      float64
	Bid       bool
	Timestamp int64
}

type OrderBookData struct {
	TotalBidVolume float64
	TotalAskVolume float64
	Asks           []*Order
	Bids           []*Order
}

type CancelOrderRequest struct {
	Bid bool
	ID  int64
}

func (e *Exchange) cancelOrder(c echo.Context) error {
	idString := c.Param("id")
	id, _ := strconv.Atoi(idString)

	ob := e.orderbooks[MarketETH]
	order := ob.Orders[int64(id)]
	//limit.DeleteOrder(order)
	//return nil
	ob.CancelOrder(order)
	return c.JSON(http.StatusOK, map[string]any{"message": "order canceled"})
}

func (e *Exchange) handleGetMarket(c echo.Context) error {
	market := Market(c.Param("market"))
	ob, ok := e.orderbooks[market]
	if !ok {
		return c.JSON(http.StatusBadRequest, map[string]any{"message": "market not found"})
	}
	orderbookData := OrderBookData{
		TotalBidVolume: ob.BidTotalVolume(),
		TotalAskVolume: ob.AskTotalVolume(),
		Asks:           []*Order{},
		Bids:           []*Order{},
	}
	for _, limit := range ob.Asks() {
		for _, order := range limit.Orders {
			o := Order{
				ID:        order.ID,
				Price:     limit.Price,
				Size:      order.Size,
				Bid:       order.Bid,
				Timestamp: order.Timestamp,
			}
			orderbookData.Asks = append(orderbookData.Asks, &o)
		}
	}
	for _, limit := range ob.Bids() {
		for _, order := range limit.Orders {
			o := Order{
				ID:        order.ID,
				Price:     limit.Price,
				Size:      order.Size,
				Bid:       order.Bid,
				Timestamp: order.Timestamp,
			}
			orderbookData.Bids = append(orderbookData.Bids, &o)
		}
	}

	return c.JSON(http.StatusOK, orderbookData)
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
type MatchedOrders struct {
	Price float64
	Size  float64
	ID    int64
}

func (e *Exchange) handlePlaceOrder(c echo.Context) error {
	var placeOrderData PlaceOrderRequest
	if err := json.NewDecoder(c.Request().Body).Decode(&placeOrderData); err != nil {
		return err
	}
	market := Market(placeOrderData.Market)

	ob := e.orderbooks[market]

	order := orderbook.NewOrder(placeOrderData.Bid, placeOrderData.Size)

	if placeOrderData.Type == LimitOrder {
		ob.PlaceLimitOrder(placeOrderData.Price, order)
		return c.JSON(http.StatusOK, map[string]any{"message": "Limit Order Placed"})
	}

	//var(
	//	bid *orderbook.Order
	//	ask *orderbook.Order
	//
	//)

	if placeOrderData.Type == MarketOrder {
		matches := ob.PlaceMarketOrder(order)
		matchedOrders := make([]*MatchedOrders, len(matches))

		isBid := false
		if order.Bid {
			isBid = true
		}

		for i := range matchedOrders {
			id := matches[i].Bid.ID
			if isBid {
				id = matches[i].Ask.ID
			}
			matchedOrders[i] = &MatchedOrders{
				ID:    id,
				Size:  matches[i].SizeFilled,
				Price: matches[i].Price,
			}
		}
		return c.JSON(http.StatusOK, map[string]any{"matches": matchedOrders})
	}

	return c.JSON(http.StatusBadRequest, map[string]any{"message": "Bad Request"})
}
