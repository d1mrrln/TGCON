package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var (
	infoLogger  *log.Logger
	errorLogger *log.Logger

	mu    sync.Mutex
	onLog func()
)

const (
	yellow = "\033[33m"
	green  = "\033[32m"
	red    = "\033[31m"
	reset  = "\033[0m"
)

func ConsoleMessage(msgType string, v ...interface{}) func() {

	switch msgType {
	case "clear":
		fmt.Print("\r\033[K")
		return func() {}
	case "info":
		log.Println("[INFO] " + fmt.Sprint(v...))
	case "error":
		log.Println(red + "[ERROR] " + fmt.Sprint(v...) + reset)
	case "success":
		log.Println(green + "[OK] " + fmt.Sprint(v...) + reset)
	case "warn":
		log.Println(yellow + "[WARNING] " + fmt.Sprint(v...) + reset)
	case "wait":
		message := fmt.Sprint(v...)
		done := make(chan struct{})
		var wg sync.WaitGroup
		wg.Add(1)

		go func() {
			defer wg.Done()
			frames := []string{"", ".", "..", "..."}
			i := 0
			for {
				select {
				case <-done:
					fmt.Print("\r\033[K")
					return
				default:
					fmt.Printf("\r\033[36m[WAIT]\033[0m %s%s", message, frames[i%len(frames)])
					time.Sleep(300 * time.Millisecond)
					i++
				}
			}
		}()

		return func() {
			close(done)
			wg.Wait() // Ждем завершения горутины
		}
	case "wait1":
		// Специальная обработка для анимированного ожидания
		message := fmt.Sprint(v...)
		done := make(chan bool)

		go func() {
			frames := []string{"", ".", "..", "..."}
			i := 0
			for {
				select {
				case <-done:
					return
				default:
					fmt.Printf("\r"+"[WAIT] "+"%s%s", message, frames[i%len(frames)])
					time.Sleep(500 * time.Millisecond)
					i++
				}
			}
		}()

		// Возвращаем канал для остановки анимации
		return func() {
			done <- true
			fmt.Print("\r\033[K") // Очистка строки
		}
	default:
		log.Printf("%s %s", strings.ToUpper(msgType), fmt.Sprint(v...))
	}
	return func() {} // Возвращаем пустую функцию, если не требуется остановка анимации
}

// Предупреждения
func WarnPrintln(v ...interface{}) {
	log.Println(yellow + "[WARN] " + fmt.Sprint(v...) + reset)
}

func WarnPrintf(format string, v ...interface{}) {
	log.Printf(yellow+"[WARN] "+format+reset, v...)
}

// Информационные логи
func InfoPrintln(v ...interface{}) {
	infoLogger.Println(v...)
	callOnLog()
}

func InfoPrintf(format string, v ...interface{}) {
	infoLogger.Printf(format, v...)
	callOnLog()
}

// Ошибки
func ErrorPrintln(v ...interface{}) {
	errorLogger.Println(v...)
	callOnLog()
}

func ErrorPrintf(format string, v ...interface{}) {
	errorLogger.Printf(format, v...)
	callOnLog()
}

// Вывод состояния с [WAIT], без перехода строки (анимация)
func WaitPrintf(format string, v ...interface{}) {
	fmt.Printf("\r[WAIT] "+format, v...)
}

// Вывод успешного завершения [OK]
func OkPrintf(format string, v ...interface{}) {
	fmt.Printf("\r[OK]   "+format+"\n", v...)
}

// Вывод ошибки [FAIL]
func FailPrintf(format string, v ...interface{}) {
	fmt.Printf("\r[FAIL] "+format+"\n", v...)
}

// Задает функцию, вызываемую после каждого лога
func SetOnLog(f func()) {
	mu.Lock()
	defer mu.Unlock()
	onLog = f
}

func callOnLog() {
	mu.Lock()
	defer mu.Unlock()
	if onLog != nil {
		onLog()
	}
}

func showWait(message string, action func() bool) bool {
	done := make(chan bool)

	go func() {
		frames := []string{"", ".", "..", "..."}
		i := 0
		for {
			select {
			case <-done:
				return
			default:
				fmt.Printf("\r[WAIT] %s%s", message, frames[i%len(frames)])
				time.Sleep(500 * time.Millisecond)
				i++
			}
		}
	}()

	success := action()
	done <- true
	fmt.Print("\r") // очистить строку

	return success
}

// Инициализация логгера: создание папки и открытие файла
func Init() {
	log.SetFlags(0)
	err := os.MkdirAll("logs", 0755)
	if err != nil {
		log.Fatalf("Не удалось создать папку logs: %v", err)
	}

	fileName := time.Now().Format("2006-01-02_15-04-05") + ".log"
	logPath := filepath.Join("logs", fileName)

	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0666)
	if err != nil {
		log.Fatalf("Не удалось открыть файл логов: %v", err)
	}

	multiInfoWriter := io.MultiWriter(os.Stdout, logFile)
	multiErrorWriter := io.MultiWriter(os.Stderr, logFile)

	infoLogger = log.New(multiInfoWriter, "", 0)
	errorLogger = log.New(multiErrorWriter, "", 0)
}
