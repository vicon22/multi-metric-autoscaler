package collectors

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
)

type PrometheusResponse struct {
	Status string `json:"status"`
	Data   struct {
		Result []struct {
			Value []interface{} `json:"value"`
		} `json:"result"`
	} `json:"data"`
}

func QueryPrometheus(serverAddress, query string) (float64, error) {
	u := fmt.Sprintf("%s/api/v1/query?query=%s", serverAddress, url.QueryEscape(query))

    log.Printf("[Prometheus] Querying: %s", u)

	resp, err := http.Get(u)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	var result PrometheusResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, err
	}

	if len(result.Data.Result) == 0 {
		return 0, nil
	}

	valueStr := result.Data.Result[0].Value[1].(string)

	var value float64
	fmt.Sscanf(valueStr, "%f", &value)

    log.Printf("[Prometheus] Result: %f", value)
	return value, nil
}