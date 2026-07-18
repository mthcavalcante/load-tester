// Command loadtester is a CLI load-testing tool: it fires a fixed number
// of HTTP requests at a URL, spread across a fixed number of concurrent
// workers, and prints a report of the resulting status codes.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/mthcavalcante/load-tester/internal/loadtest"
)

func main() {
	url := flag.String("url", "", "URL do servico a ser testado (obrigatorio)")
	requests := flag.Int("requests", 0, "Numero total de requisicoes a serem realizadas (obrigatorio)")
	concurrency := flag.Int("concurrency", 1, "Numero de chamadas simultaneas")
	flag.Parse()

	if *url == "" {
		fmt.Fprintln(os.Stderr, "erro: --url e obrigatorio")
		flag.Usage()
		os.Exit(2)
	}
	if *requests <= 0 {
		fmt.Fprintln(os.Stderr, "erro: --requests deve ser maior que zero")
		flag.Usage()
		os.Exit(2)
	}
	if *concurrency <= 0 {
		fmt.Fprintln(os.Stderr, "erro: --concurrency deve ser maior que zero")
		flag.Usage()
		os.Exit(2)
	}

	report, err := loadtest.Run(context.Background(), loadtest.Config{
		URL:         *url,
		Requests:    *requests,
		Concurrency: *concurrency,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "erro ao executar o teste de carga: %v\n", err)
		os.Exit(1)
	}

	fmt.Print(report)
}
