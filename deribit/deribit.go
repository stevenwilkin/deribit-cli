package deribit

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"os"
	"strconv"
)

type Deribit struct {
	ApiId     string
	ApiSecret string
	Test      bool
}

func (d *Deribit) hostname() string {
	if d.Test {
		return "test.deribit.com"
	} else {
		return "www.deribit.com"
	}
}

func (d *Deribit) get(path string, params url.Values, result interface{}) error {
	u := url.URL{
		Scheme:   "https",
		Host:     d.hostname(),
		Path:     path,
		RawQuery: params.Encode()}

	req, err := http.NewRequest("GET", u.String(), nil)
	if err != nil {
		return err
	}

	token := base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%s", d.ApiId, d.ApiSecret)))

	req.Header.Set("Authorization", fmt.Sprintf("Basic %s", token))
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	json.Unmarshal(body, result)

	return nil
}

func (d *Deribit) GetInstruments() []instrument {
	var response instrumentsResponse
	err := d.get(
		"/api/v2/public/get_instruments",
		url.Values{"currency": {"BTC"}, "kind": {"future"}},
		&response)
	if err != nil {
		return []instrument{}
	}

	return response.Result
}

func (d *Deribit) GetOrders() []order {
	var response ordersResponse
	err := d.get(
		"/api/v2/private/get_open_orders",
		url.Values{"kind": {"future"}},
		&response)
	if err != nil {
		return []order{}
	}

	return response.Result
}

func (d *Deribit) CancelOrder(id string) error {
	var response struct{}
	err := d.get(
		"/api/v2/private/cancel",
		url.Values{"order_id": {id}},
		&response)
	if err != nil {
		return err
	}

	return nil
}

func (d *Deribit) LimitOrder(instrument string, amount int, price float64, buy bool) (string, error) {
	v := url.Values{}
	v.Set("instrument_name", instrument)
	v.Set("amount", strconv.Itoa(amount))
	v.Set("price", strconv.FormatFloat(price, 'f', 2, 64))
	v.Set("post_only", "true")
	v.Set("reject_post_only", "true")

	path := "/api/v2/private/buy"
	if !buy {
		path = "/api/v2/private/sell"
	}

	var response orderResponse
	if err := d.get(path, v, &response); err != nil {
		return "", err
	}

	if response.Error.Message != "" {
		return "", errors.New(response.Error.Message)
	}

	return response.Result.Order.OrderId, nil
}

func NewDeribitFromEnv() *Deribit {
	return &Deribit{
		ApiId:     os.Getenv("DERIBIT_API_ID"),
		ApiSecret: os.Getenv("DERIBIT_API_SECRET"),
		Test:      os.Getenv("TESTNET") != ""}
}
