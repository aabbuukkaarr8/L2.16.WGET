package wget

import (
	"github.com/gocolly/colly/v2"
	"log"
	"os"
	"path/filepath"
	"time"
)

func Collector(startUrl string, outputDir string, depth int) {

	c := colly.NewCollector(
		colly.MaxDepth(depth),
		colly.Async(true),
	)
	c.Limit(&colly.LimitRule{
		DomainGlob:  "*.webscraper.io", // разрешаем все поддомены
		Parallelism: 2,                 // одновременно 2 запроса
		Delay:       1 * time.Second,   // пауза между
	})

	os.Mkdir(outputDir, 0755)
	// OnResponse - сохранение всех файлоф и создание самого файла
	c.OnResponse(func(r *colly.Response) {
		filePath := urlToFilePath(r.Request.URL.String(), outputDir)
		err := os.MkdirAll(filepath.Dir(filePath), 0755)
		if err != nil {
			log.Println(err)
		}
		err = os.WriteFile(filePath, r.Body, 0644)
		if err != nil {
			log.Println(err)
		}
	})
	// Сохраняем JS
	c.OnHTML("script[src]", func(e *colly.HTMLElement) {
		src := e.Request.AbsoluteURL(e.Attr("src"))
		err := c.Visit(src)
		if err != nil {
			log.Println("Download js error - ", err)
		}
		e.DOM.SetAttr("src", urlToFilePath(src, outputDir))
	})
	// сохраняем картинки с сайта
	c.OnHTML("img[src]", func(e *colly.HTMLElement) {
		src := e.Request.AbsoluteURL(e.Attr("src"))
		err := c.Visit(src)
		if err != nil {
			log.Println("Download img error - ", err)
		}
		e.DOM.SetAttr("src", urlToFilePath(src, outputDir))
	})
	// сохраняем css
	c.OnHTML("link[rel='stylesheet']", func(e *colly.HTMLElement) {
		href := e.Request.AbsoluteURL(e.Attr("href"))
		err := c.Visit(href)
		if err != nil {
			log.Println("Download css error - ", err)
		}
		e.DOM.SetAttr("href", urlToFilePath(href, outputDir)) // локальная ссылка
	})
	// Сохраняем HTML
	err := c.Visit(startUrl)
	if err != nil {
		log.Println("Visit error:", err)
	}
	c.Wait()

}
