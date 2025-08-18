package main

import (
	"tgcon/internal/app"
	"tgcon/pkg/logger"
)

func main() {
	logger.Init()
	app.Run()
}
