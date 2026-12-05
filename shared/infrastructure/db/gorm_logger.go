package db

import (
	"io"
	"log"
	"os"
	"time"

	gormlogger "gorm.io/gorm/logger"
)

// newGormLogger returns the shared GORM logger. ParameterizedQueries prevents
// SQL parameter values (email, phone, OTP) from reaching the application log;
// IgnoreRecordNotFoundError keeps expected lookup misses out of logs.
func newGormLogger() gormlogger.Interface {
	return newGormLoggerWithWriter(os.Stdout)
}

func newGormLoggerWithWriter(w io.Writer) gormlogger.Interface {
	return gormlogger.New(log.New(w, "", log.LstdFlags), gormlogger.Config{
		SlowThreshold:             200 * time.Millisecond,
		LogLevel:                  gormlogger.Warn,
		IgnoreRecordNotFoundError: true,
		ParameterizedQueries:      true,
		Colorful:                  false,
	})
}
