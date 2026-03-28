package main

import (
	"log"

	"rrtxt/rtlog/logger"

	"github.com/elastic/go-elasticsearch/v9"
)

const (
	BufferSize   = 1024
	BatchSize    = 100
	ElasticIndex = "rtlog"

	// Must match ELASTIC_PASSWORD in docker-compose (elastic user).
	elasticUser     = "elastic"
	elasticPassword = "changeme"
)

func main() {
	fileSink, err := logger.NewFileSink("app.log")
	if err != nil {
		log.Fatal(err)
	}

	cfg := elasticsearch.Config{
		Addresses: []string{"http://localhost:9200"},
		Username:  elasticUser,
		Password:  elasticPassword,
	}

	esClient, err := elasticsearch.NewClient(cfg)
	if err != nil {
		log.Fatal(err)
	}

	elasticSink, err := logger.NewElasticSink(esClient, ElasticIndex)
	if err != nil {
		log.Fatal(err)
	}

	logger := logger.NewLogger("order-service", BufferSize, BatchSize, fileSink, elasticSink)
	defer logger.Close()

	step := logger.NewStep("checkout").WithTrace("abc123")

	step.Log("validate_cart_now", nil)
	step.Log("calculate_total", map[string]interface{}{
		"items": 3,
	})

	step.Log("call_payment", nil)

	step.Done()
}
