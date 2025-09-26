package main

import (
	"L2.16-WGET/internal/flags"
	"L2.16-WGET/internal/wget"
	"fmt"
)

func main() {
	flags.ParseFlags()

	fmt.Println("Стартовый URL:", flags.StartURL)
	fmt.Println("Выходная папка:", flags.OutputDir)
	fmt.Println("Глубина рекурсии:", flags.Depth)

	wget.Collector(flags.StartURL, flags.OutputDir, flags.Depth)

}
