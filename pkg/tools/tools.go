package tools

import (
	"fmt"
	"log/slog"
	"runtime"
	"strconv"
	"strings"
)

func MessageForBot(message string) bool {
	ToLowerMessage := strings.ToLower(strings.TrimSpace(message))
	return strings.Contains(ToLowerMessage, "дух")
}

func GetSlogLevelByName(logLevel string) slog.Level {
	switch logLevel {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}

}

func GetPlace() string {
	_, file, line, _ := runtime.Caller(1)
	split := strings.Split(file, "/")
	StartFile := split[len(split)-1]
	place := fmt.Sprintf("%s:%s", StartFile, strconv.Itoa(line))
	return place
}
