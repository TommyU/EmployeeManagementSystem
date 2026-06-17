package logger

import (
	"log"
	"os"
)

var std = log.New(os.Stdout, "[EMS] ", log.LstdFlags|log.Lshortfile)

func Info(format string, args ...interface{}) {
	std.Printf("INFO "+format, args...)
}

func Error(format string, args ...interface{}) {
	std.Printf("ERROR "+format, args...)
}
