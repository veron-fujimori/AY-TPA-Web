package logger

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"
)

type LogLevel int

const (
	LevelDebug LogLevel = iota
	LevelInfo
	LevelWarn
	LevelError
	LevelFatal
)

var currentLevel LogLevel = LevelInfo
var levelMap = map[string]LogLevel{
	"DEBUG": LevelDebug,
	"INFO":  LevelInfo,
	"WARN":  LevelWarn,
	"ERROR": LevelError,
	"FATAL": LevelFatal,
}

var levelPrefix = map[LogLevel]string{
	LevelDebug: "[DEBUG] ",
	LevelInfo:  "[INFO]  ",
	LevelWarn:  "[WARN]  ",
	LevelError: "[ERROR] ",
	LevelFatal: "[FATAL] ",
}

func init() {

	envLevel := os.Getenv("APP_LOG_LEVEL")
	if envLevel != "" {
		levelString := strings.ToUpper(envLevel)
		if level, ok := levelMap[levelString]; ok {
			currentLevel = level
			log.Printf("[Logger Init] Log level set from environment to: %s", levelString)
		} else {
			log.Printf("[Logger Init] Invalid APP_LOG_LEVEL value '%s'. Using default: INFO", envLevel)
		}
	} else {
		log.Printf("[Logger Init] APP_LOG_LEVEL not set. Using default: INFO")
	}

	log.SetOutput(os.Stdout)
	log.SetFlags(0)
}

func logf(level LogLevel, format string, v ...interface{}) {
	if level >= currentLevel {
		prefix := fmt.Sprintf("%s %s", time.Now().Format("2006/01/02 15:04:05"), levelPrefix[level])
		message := fmt.Sprintf(format, v...)
		fmt.Fprintf(os.Stdout, "%s%s\n", prefix, message)

		if level == LevelFatal {
			os.Exit(1)
		}
	}
}

func Debug(format string, v ...interface{}) {
	logf(LevelDebug, format, v...)
}

func Info(format string, v ...interface{}) {
	logf(LevelInfo, format, v...)
}

func Warn(format string, v ...interface{}) {
	logf(LevelWarn, format, v...)
}

func Error(format string, v ...interface{}) {
	logf(LevelError, format, v...)
}

func Fatal(format string, v ...interface{}) {
	logf(LevelFatal, format, v...)
}
