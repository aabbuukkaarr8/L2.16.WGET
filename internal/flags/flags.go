package flags

import (
	"flag"
	"fmt"
	"os"
)

var (
	StartURL  string
	OutputDir string
	Depth     int
)

func ParseFlags() {
	flag.StringVar(&StartURL, "url", "", "URL для скачивания")
	flag.StringVar(&OutputDir, "output", "./mirror", "Папка для сохранения сайта")
	flag.IntVar(&Depth, "depth", 1, "Глубина рекурсии")

	flag.Parse()

	if StartURL == "" {
		fmt.Println("Укажите URL: --url https://example.com")
		os.Exit(1)
	}
}
