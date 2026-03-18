package logger

import (
	"os"

	"github.com/sirupsen/logrus"
)

// Log — глобальный экземпляр логгера.
var Log = logrus.New()

func init() {
	// Формат: время + уровень + сообщение
	Log.SetFormatter(&logrus.TextFormatter{
		FullTimestamp:   true,
		TimestampFormat: "2006-01-02 15:04:05",
	})

	Log.SetOutput(os.Stdout)

	// Уровень по умолчанию — DEBUG (показывает ERROR, INFO, DEBUG)
	// В проде можно поменять на logrus.InfoLevel через переменную окружения
	level := os.Getenv("LOG_LEVEL")
	switch level {
	case "error":
		Log.SetLevel(logrus.ErrorLevel)
	case "info":
		Log.SetLevel(logrus.InfoLevel)
	default:
		Log.SetLevel(logrus.DebugLevel)
	}
}
