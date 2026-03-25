package collectors

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type CustomCollector struct{}

func init() {
	Register("custom", &CustomCollector{})
}

func (c *CustomCollector) Collect(metadata map[string]string) (float64, error) {
	host := metadata["host"]

	log.Printf("[Custom] Querying: %s", host)

	resp, err := http.Get(host)
	if err != nil {
		log.Printf("[Custom] Request error: %v", err)
		return 0, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("[Custom] Read error: %v", err)
		return 0, err
	}

	str := strings.TrimSpace(string(body))

	value, err := strconv.ParseFloat(str, 64)
	if err != nil {
		log.Printf("[Custom] Parse error: %v", err)
		return 0, fmt.Errorf("cannot parse metric '%s': %v", str, err)
	}

	log.Printf("[Custom] Metric: %f", value)

	return value, nil
}