package logger

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/sirupsen/logrus"
	"gopkg.in/natefinch/lumberjack.v2"
)

var Log *logrus.Logger

type ConsoleFormatter struct{}

func (f *ConsoleFormatter) Format(entry *logrus.Entry) ([]byte, error) {
	var levelColor string
	switch entry.Level {
	case logrus.DebugLevel, logrus.TraceLevel:
		levelColor = "\x1b[37m"
	case logrus.InfoLevel:
		levelColor = "\x1b[32m"
	case logrus.WarnLevel:
		levelColor = "\x1b[33m"
	case logrus.ErrorLevel, logrus.FatalLevel, logrus.PanicLevel:
		levelColor = "\x1b[31m"
	default:
		levelColor = "\x1b[36m"
	}

	timestamp := entry.Time.Format("2006-01-02T15:04:05.000Z07:00")
	context := entry.Data["context"]
	if context == nil {
		context = "App"
	}
	
	msg := fmt.Sprintf("%s \x1b[33m[%s]\x1b[0m %s%s\x1b[0m: %s\n",
		timestamp,
		context,
		levelColor,
		strings.ToUpper(entry.Level.String()),
		entry.Message,
	)

	return []byte(msg), nil
}

func Init() {
	Log = logrus.New()

	fileRotator := &lumberjack.Logger{
		Filename:   "logs/application.log",
		MaxSize:    20,
		MaxBackups: 0,
		MaxAge:     14,
		Compress:   true,
		LocalTime:  true,
	}

	mw := io.MultiWriter(os.Stdout, fileRotator)
	Log.SetOutput(mw)

	Log.SetFormatter(&ConsoleFormatter{})

	Log.SetLevel(logrus.InfoLevel)
}

func Info(context string, message string) {
	Log.WithField("context", context).Info(message)
}

func Error(context string, message string, err error) {
	Log.WithFields(logrus.Fields{
		"context": context,
		"error":   err,
	}).Error(message)
}