package app

import (
	"context"
	"net"

	//"net/http"
	"os"
	"tgcon/internal/commands"
	"tgcon/internal/console"

	"tgcon/internal/telegram"
	"tgcon/pkg/db"
	"tgcon/pkg/logger"
	"time"

	//github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func Run() {
	startTime := time.Now()
	commands.Init(startTime)
	logger.ConsoleMessage("info", "Запуск сервера") // Явно указываем тип

	// ЗАГРУЗКА КОНФИГА
	if err := godotenv.Load("cfg/.env"); err != nil {
		logger.ConsoleMessage("error", "Загрузка конфига:", err)
		logger.ErrorPrintln("Сервер будет остановлен через 10 секунд...")
		time.Sleep(10 * time.Second)
		os.Exit(1)
	}
	logger.ConsoleMessage("success", "Загрузка конфига")

	// ПОДКЛЮЧЕНИЕ К БАЗЕ ДАННЫХ
	stopWait := logger.ConsoleMessage("wait", "Подключение к БД")
	conn, err := db.ConnectPostgres()
	stopWait() // Явно останавливаем анимацию ПЕРЕД выводом результата
	if err != nil {
		logger.ConsoleMessage("error", "Подключение к БД: ", err)
		time.Sleep(10 * time.Second)
		os.Exit(1)
	}
	logger.ConsoleMessage("success", "Подключение к БД")
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := conn.Close(ctx); err != nil {
			logger.ConsoleMessage("error", "Ошибка закрытия соединения:", err)
		}
	}()

	//ЗАПУСК TELEGRAM BOT

	var botUsername string
	stopWait1 := logger.ConsoleMessage("wait", "Подключение к Telegram API")
	botUsername, err = telegram.StartBotWithContext(ctx)
	stopWai1t()
	if err != nil {
		logger.ConsoleMessage("error", "Подключение к Telegram API: ", err)
		time.Sleep(10 * time.Second)
		os.Exit(1)
	}
	logger.ConsoleMessage("success", "Подключение к Telegram API")

	// Запуск консоли
	logger.ConsoleMessage("error", "Ошибка подключения к БД: ", botUsername)
	logger.ConsoleMessage("info", "Консольный интерфейс запущен")
	console.Start()
}
func getLocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "127.0.0.1"
	}
	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok &&
			!ipnet.IP.IsLoopback() &&
			ipnet.IP.To4() != nil {
			return ipnet.IP.String()
		}
	}
	return "127.0.0.1"
}
