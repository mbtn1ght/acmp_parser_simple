package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html/charset"
)

type Task struct {
	ID       string `json:"id"`
	Date     string `json:"date"`
	Author   string `json:"author"`
	Task     string `json:"task"`
	Language string `json:"language"`
	Result   string `json:"result"`
	Test     string `json:"test"`
	Time     string `json:"time"`
	Memory   string `json:"memory"`
}

func main() {
	resp, err := http.Get("https://acmp.ru/index.asp?main=status")
	if err != nil {
		log.Fatalf("Ошибка при запросе страницы: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		log.Fatalf("Не удалось загрузить страницу: %d", resp.StatusCode)
	}

	// 🔧 Конвертация из Windows-1251 в UTF-8
	utf8Reader, err := charset.NewReader(resp.Body, resp.Header.Get("Content-Type"))
	if err != nil {
		log.Fatalf("Ошибка конвертации кодировки: %v", err)
	}

	doc, err := goquery.NewDocumentFromReader(utf8Reader)
	if err != nil {
		log.Fatalf("Ошибка при разборе HTML: %v", err)
	}

	var task Task
	found := false

	doc.Find("table tr").EachWithBreak(func(i int, s *goquery.Selection) bool {
		cells := s.Find("td")
		if cells.Length() == 9 {
			task = Task{
				ID:       clean(cells.Eq(0).Text()),
				Date:     clean(cells.Eq(1).Text()),
				Author:   clean(cells.Eq(2).Text()),
				Task:     clean(cells.Eq(3).Text()),
				Language: clean(cells.Eq(4).Text()),
				Result:   clean(cells.Eq(5).Text()),
				Test:     clean(cells.Eq(6).Text()),
				Time:     clean(cells.Eq(7).Text()),
				Memory:   clean(cells.Eq(8).Text()),
			}
			found = true
			return false // break
		}
		return true // continue
	})

	if !found {
		log.Fatalf("Не удалось найти корректную строку таблицы.")
	}

	jsonData, err := json.MarshalIndent(task, "", "  ")
	if err != nil {
		log.Fatalf("Ошибка при формировании JSON: %v", err)
	}

	fmt.Println(string(jsonData))
}

func clean(s string) string {
	s = strings.ReplaceAll(s, "\u00a0", " ")
	s = strings.TrimSpace(s)
	return s
}
