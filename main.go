package main

import "rrtxt/rtlog/logger"

func main() {
	fileSink, _ := logger.NewFileSink("app.log")

	logger := logger.NewLogger("order-service", fileSink)

	step := logger.NewStep("checkout").WithTrace("abc123")

	step.Log("validate_cart", nil)
	step.Log("calculate_total", map[string]interface{}{
		"items": 3,
	})

	step.Log("call_payment", nil)

	step.Done()
}
