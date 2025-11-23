package main

import (
	"errors"
	"fmt"
	"log"
	"os"

	application "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/application"
	"gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/domain"
	ioreader "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/infrastructure/io_handlers/ioreader"
	iowriter "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/infrastructure/io_handlers/iowriter"
	parsers "gitlab.education.tbank.ru/backend-academy-go-2025/homeworks/hw3-logs/internal/infrastructure/parsers"
)

//блекбоксы не получилось запустить, хз как чинить

func main() {
	p := parsers.NewParser()
	r := ioreader.NewReader()
	w := iowriter.NewWriter()
	stats := domain.NewStats()

	config, err := p.ParseFlags(os.Args[1:])
	if err != nil {
		log.Println(err)
		os.Exit(2)
	}

	app := application.NewApp(config, stats, p, r, w)

	err = app.Run()
	if err != nil { // все равно видимо придется отлавливать если ошибка путей
		log.Println(err)
		if errors.Is(err, fmt.Errorf("file open error")) {
			os.Exit(2)
		}
		os.Exit(1)
	}
}
