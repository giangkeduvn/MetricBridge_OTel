package main

import (
	"fmt"
	"os"
)

const appVersion = "0.4.4"

func main() {
	fmt.Printf("%s v%s (pid=%d)\n", "MetricBridge_OTel", appVersion, os.Getpid())
}
