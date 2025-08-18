package commands

import (
	"strings"
	"time"
)

var startTime time.Time

func Init(start time.Time) {
	startTime = start
}

func ProcessCommand(input string) string {
	cmd := strings.ToLower(strings.TrimSpace(input))

	switch cmd {
	case "/clear":
		return "clear"
	case "/help":
		return "Доступные команды:\n/help - помощь\n/close, /exit - выход\n/status - статус сервера\n/restart - перезапуск сервера"
	case "/close", "/exit":
		return "exit"
	case "/status":
		uptime := time.Since(startTime).Truncate(time.Second)
		return "Сервер работает нормально. С момента запуска: " + uptime.String()
	case "/restart":
		return "restart"
	default:
		return "Неизвестная команда: " + input
	}
}
