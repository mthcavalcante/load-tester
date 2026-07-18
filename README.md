# Load Tester

CLI em Go para testes de carga em serviços web: dispara um número fixo de
requisições HTTP contra uma URL, distribuídas entre um número fixo de
chamadas simultâneas, e imprime um relatório com o resultado.

## Parâmetros

| Flag            | Obrigatório | Descrição                                   |
|-----------------|-------------|----------------------------------------------|
| `--url`         | sim         | URL do serviço a ser testado                  |
| `--requests`    | sim         | Número total de requisições a realizar        |
| `--concurrency` | não (padrão `1`) | Número de chamadas simultâneas          |

O total de requisições definido em `--requests` é sempre cumprido
exatamente, independentemente de `--concurrency` dividir esse número de
forma exata ou não.

## Como buildar a imagem

```bash
docker build -t load-tester .
```

## Como executar o teste

```bash
docker run load-tester --url=http://google.com --requests=1000 --concurrency=10
```

Saída esperada (os números variam conforme a URL testada):

```
Relatorio de Teste de Carga
===========================
URL: http://google.com
Requisicoes solicitadas: 1000
Concorrencia: 10
Tempo total: 1m8.432s

Total de requisicoes realizadas: 1000
Requisicoes com status 200: 895
Requisicoes com erro (sem resposta HTTP): 105
```

Quando o serviço testado retorna outros códigos HTTP (404, 500, etc.), o
relatório mostra a distribuição completa:

```
Distribuicao de outros status HTTP:
  404: 26
  500: 20
```

Requisições que nem chegam a receber uma resposta HTTP (timeout, conexão
recusada, DNS, etc.) são contadas à parte, em "Requisicoes com erro".

## Rodando sem Docker

```bash
go run ./cmd/loadtester --url=http://localhost:8080 --requests=100 --concurrency=10
```

## Arquitetura

```
cmd/loadtester/main.go     # parseia as flags e imprime o relatório
internal/loadtest/
├── runner.go                # motor do teste: worker pool, garante o total exato de requisicoes
└── report.go                 # agregação e formatação do relatório
```

A lógica de execução (`loadtest.Run`) é independente da camada de CLI —
recebe uma `Config{URL, Requests, Concurrency}` e devolve um `Report`,
o que a torna fácil de testar isoladamente (veja
[`internal/loadtest/runner_test.go`](internal/loadtest/runner_test.go)).

## Rodando os testes automatizados

```bash
go test ./... -v
```

Os testes usam `httptest.Server` para verificar, sem depender de rede
externa:

- que o número exato de requisições configurado é sempre realizado,
  mesmo quando não é múltiplo da concorrência;
- que o número de chamadas simultâneas nunca ultrapassa `--concurrency`;
- que a distribuição de status codes (200, 404, 500...) é contabilizada
  corretamente;
- que falhas de conexão são contadas separadamente dos status HTTP.
