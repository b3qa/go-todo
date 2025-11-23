package services

import (
	"context"
	"os"
	"strconv"
	"time"
)

func GetContext() (context.Context, context.CancelFunc) {
	timeout, _ := strconv.Atoi(os.Getenv("DB_TIMEOUT_SECONDS"))
	return context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
}
