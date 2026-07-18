package loadtest

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// Report summarizes the outcome of a load test run.
type Report struct {
	URL         string
	Requests    int
	Concurrency int
	Duration    time.Duration

	TotalDone   int
	StatusCodes map[int]int // e.g. {200: 950, 404: 30, 500: 20}
	Errors      int         // requests that never got an HTTP response (timeouts, connection refused, ...)
}

// String renders the report exactly as printed to the console.
func (r Report) String() string {
	var b strings.Builder

	fmt.Fprintln(&b, "Relatorio de Teste de Carga")
	fmt.Fprintln(&b, "===========================")
	fmt.Fprintf(&b, "URL: %s\n", r.URL)
	fmt.Fprintf(&b, "Requisicoes solicitadas: %d\n", r.Requests)
	fmt.Fprintf(&b, "Concorrencia: %d\n", r.Concurrency)
	fmt.Fprintf(&b, "Tempo total: %s\n", r.Duration.Round(time.Millisecond))
	fmt.Fprintln(&b)
	fmt.Fprintf(&b, "Total de requisicoes realizadas: %d\n", r.TotalDone)
	fmt.Fprintf(&b, "Requisicoes com status 200: %d\n", r.StatusCodes[200])

	others := make([]int, 0, len(r.StatusCodes))
	for code := range r.StatusCodes {
		if code == 200 {
			continue
		}
		others = append(others, code)
	}
	sort.Ints(others)

	if len(others) > 0 {
		fmt.Fprintln(&b, "Distribuicao de outros status HTTP:")
		for _, code := range others {
			fmt.Fprintf(&b, "  %d: %d\n", code, r.StatusCodes[code])
		}
	}

	if r.Errors > 0 {
		fmt.Fprintf(&b, "Requisicoes com erro (sem resposta HTTP): %d\n", r.Errors)
	}

	return b.String()
}
