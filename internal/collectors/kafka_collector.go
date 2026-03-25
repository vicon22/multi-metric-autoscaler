package collectors

import (
	"fmt"
	"log"
	"strconv"

	"github.com/IBM/sarama"
)

type KafkaCollector struct{}

func init() {
	Register("kafka", &KafkaCollector{})
}

func (k *KafkaCollector) Collect(metadata map[string]string) (float64, error) {
	servers := metadata["bootstrapServers"]
	group := metadata["consumerGroup"]
	topic := metadata["topic"]

	log.Printf("[Kafka] Connecting to: %s", servers)

	config := sarama.NewConfig()
	config.Version = sarama.V2_5_0_0
	client, err := sarama.NewClient([]string{servers}, config)
	if err != nil {
		log.Printf("[Kafka] Client error: %v", err)
		return 0, err
	}
	defer client.Close()

	// get partitions
	partitions, err := client.Partitions(topic)
	if err != nil {
		return 0, fmt.Errorf("cannot get partitions: %v", err)
	}

	var totalLag int64 = 0

	for _, partition := range partitions {
		// latest produced offset
		latestOffset, err := client.GetOffset(topic, partition, sarama.OffsetNewest)
		if err != nil {
			return 0, fmt.Errorf("cannot get latest offset: %v", err)
		}

		// consumer group committed offset
		offsetManager, err := sarama.NewOffsetManagerFromClient(group, client)
		if err != nil {
			return 0, fmt.Errorf("cannot get offset manager: %v", err)
		}

		partitionManager, err := offsetManager.ManagePartition(topic, partition)
		if err != nil {
			return 0, fmt.Errorf("cannot manage partition: %v", err)
		}

		committedOffset, _ := partitionManager.NextOffset()
		if committedOffset < 0 {
			committedOffset = 0
		}

		lag := latestOffset - committedOffset
		totalLag += lag

		partitionManager.Close()
		offsetManager.Close()
	}

	log.Printf("[Kafka] Total lag for %s: %d", topic, totalLag)

	return float64(totalLag), nil
}