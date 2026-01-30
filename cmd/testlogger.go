package main

import (
	"filelogger"
	"fmt"
)

func main() {
	for i := range 10 {
		filelogger.LogInfo(i)
		filelogger.LogDebug(i * 10)
		filelogger.LogError(i * 100)
	}

	logger := filelogger.CreateLogger(false, "EVENTS")
	for i := range 100 {
		logger(fmt.Sprintf("Event: %d", i))
	}
}
