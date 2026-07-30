package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

func main() {
	urls := []string{
		"https://www.google.com",
		"https://www.facebook.com",
		"https://www.youtube.com",
		"https://www.twitter.com",
		"https://www.reddit.com",
		"https://www.instagram.com",
		"https://www.pinterest.com",
		"https://www.linkedin.com",
		"https://www.yahoo.com",
	}

	var wg sync.WaitGroup
	inicio := time.Now()

	fmt.Printf("Iniciando processamento...\n")

	for _, url := range urls {
		wg.Add(1)
		go verifyServiceStatus(url, &wg)
	}

	wg.Wait()

	fmt.Printf("Processamento finalizado. Tempo: %.2fs\n", time.Since(inicio).Seconds())
}

func verifyServiceStatus(url string, wg *sync.WaitGroup) {
	defer wg.Done()

	start := time.Now()

	_, err := http.Get(url)

	periodo := time.Since(start).Seconds()
	if err != nil {
		fmt.Printf("Erro ao consultar serviço [%s] [%.2fs]\n", url, periodo)
	} else {
		fmt.Printf("Serviço [%s] está online [%.2fs]\n", url, periodo)
	}
}
