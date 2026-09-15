package apiCalls

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

var BaseURL = "https://api.poe2scout.com/poe2/Leagues"

type priceLog struct {
	Price    float64 `json:"Price"`
	Quantity int64   `json:"Quantity"`
}

type currencyItems struct {
	Name            string     `json:"ApiId"`
	Text            string     `json:"Text"`
	CurrentPrice    float64    `json:"CurrentPrice"`
	CurrentQuantity int32      `json:"CurrentQuantity"`
	PriceLogs       []priceLog `json:"PriceLogs"`
}

type currencyData struct {
	Items []currencyItems `json:"Items"`
}

func CallApi(client *http.Client, leagueName string, pageNumber int) (currencyData, error) {
	reqUrl := fmt.Sprintf("%s/%s/Currencies/ByCategory?category=currency&pageNumber=%d&pageSize=100", BaseURL, leagueName, pageNumber)

	req, err := http.NewRequest(http.MethodGet, reqUrl, nil)
	if err != nil {
		return currencyData{}, fmt.Errorf("error creating request: %w", err)
	}

	req.Header.Set("User-Agent", "Poe2ScoutGoClient/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return currencyData{}, fmt.Errorf("error executing GET request: %w", err)
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return currencyData{}, fmt.Errorf("error reading response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return currencyData{}, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(bodyBytes))
	}

	var respStruct currencyData
	if err := json.Unmarshal(bodyBytes, &respStruct); err != nil {
		return currencyData{}, fmt.Errorf("error unmarshaling response: %w", err)
	}

	return respStruct, nil
}
