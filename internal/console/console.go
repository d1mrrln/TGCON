package console

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"tgcon/internal/commands"
	"tgcon/pkg/logger"
	"time"
)

var mu sync.Mutex

func clearConsole() {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("cmd", "/c", "cls")
	default:
		cmd = exec.Command("clear")
	}
	cmd.Stdout = os.Stdout
	_ = cmd.Run()
}

func printPrompt() {
	mu.Lock()
	defer mu.Unlock()
	fmt.Print("> ")
}

func Start() {
	reader := bufio.NewReader(os.Stdin)

	// Просто пишем логи, без перерисовки промпта
	logger.SetOnLog(func() {
		// ничего не делаем
	})

	for {
		printPrompt()
		line, err := reader.ReadString('\n')
		if err != nil {
			logger.ErrorPrintln("Ошибка чтения из консоли:", err)
			continue
		}

		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		if !strings.HasPrefix(line, "/") {
			fmt.Println("Команды должны начинаться с '/'")
			continue
		}

		logger.InfoPrintf("Команда из консоли: %s", line)
		resp := commands.ProcessCommand(line)

		switch resp {
		case "exit":
			logger.InfoPrintln("Завершение приложения по команде из консоли...")
			fmt.Println("Завершение приложения через 5 секунд...")
			time.Sleep(5 * time.Second)
			os.Exit(0)
		case "restart":
			logger.InfoPrintln("Перезапуск приложения по команде из консоли...")
			fmt.Println("Перезапуск приложения через 5 секунд...")
			time.Sleep(5 * time.Second)
			os.Exit(3)
		case "clear":
			clearConsole()
		default:
			fmt.Println(resp)
		}
	}
}
