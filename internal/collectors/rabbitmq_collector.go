package collectors

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type RabbitMQQueueResponse struct {
	Messages int `json:"messages"`
}

type RabbitMQCollector struct{}

func init() {
	Register("rabbitmq", &RabbitMQCollector{})
}

func (r *RabbitMQCollector) Collect(metadata map[string]string) (float64, error) {
    host := metadata["host"]
	queueName := metadata["queueName"]
	url := fmt.Sprintf("%s/api/queues/%%2F/%s", host, queueName)

	log.Printf("[RabbitMQ] Querying: %s", url)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return 0, err
	}

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("[RabbitMQ] Request error: %v", err)
		return 0, err
	}
	defer resp.Body.Close()

	var result RabbitMQQueueResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Printf("[RabbitMQ] Decode error: %v", err)
		return 0, err
	}

	log.Printf("[RabbitMQ] Queue length: %d", result.Messages)

	return float64(result.Messages), nil
}
