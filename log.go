package filelogger

import (
	"fmt"
	"os"
	"strings"
	"time"
)

var logDirectory string

var LogInfo func(any)
var LogError func(any)
var LogDebug func(any)

func init() {
	logDirectory = "logs"
	os.MkdirAll(logDirectory, os.FileMode(0777))

	LogInfo = CreateLogger(true, "INFO")
	LogError = CreateLogger(true, "ERROR")
	LogDebug = CreateLogger(true, "DEBUG")
}

func CreateLogger(showTime bool, prefix string) func(any) {
	filename := fmt.Sprintf("%s/%s.txt", logDirectory, strings.ToLower(prefix))
	out, err := os.Create(filename)

	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create logger: %s, error: %v\n", prefix, err)
		return func(any) {}
	}

	return func(message any) {
		if showTime {
			fmt.Fprintf(out, "%v\t", time.Now().Local())
		}

		fmt.Fprintf(out, "%s: %v\n", prefix, message)
	}
}
