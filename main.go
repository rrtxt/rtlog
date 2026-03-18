package main

import "rrtxt/rtlog/logger"

const BufferSize = 1024

func main() {
	fileSink, _ := logger.NewFileSink("app.log")

	logger := logger.NewLogger("order-service", BufferSize, fileSink)
	defer logger.Close()

	step := logger.NewStep("checkout").WithTrace("abc123")

	step.Log("validate_cart", nil)
	step.Log("calculate_total", map[string]interface{}{
		"items": 3,
	})

	step.Log("call_payment", nil)

	step.Done()
}
