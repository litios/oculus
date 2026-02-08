package main

import (
	"log"
	"os"
)

func SetupLogger() *log.Logger {
	return log.New(os.Stdout, "| ", log.LstdFlags|log.Lmsgprefix)

}
