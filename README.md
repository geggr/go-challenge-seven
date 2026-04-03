# Serviço de Leilão

Esse projeto é uma API para criação de leilão e ofertas.

## Como rodar?

### Opção A: Docker Compose

```bash
docker compose up --build
```

O servidor estará disponível em: `http://localhost:8080`.

### Opção B: Local

1. Instalar GO 1.25+ installed.
2. Instalar MongoDB
3. Configurar as variáveis de ambiente corretamente em `cmd/auction/.env`

```bash
go run ./cmd/auction
```

## Variáveis de Ambiente 
Todos as variáveis de duração estão no formato suportado pelo `time.parseDuration`, por exemplo: `200ms`, `10s`, `2m`, `1h`.

- `AUCTION_DURATION`
  - Quanto tempo o leilão ficará disponível após a abertura.
  - Quando o tempo esgotar uma goroutine automaticamente irá mudar o status do leilão para `Completed` no banco de dados.
  - Default: 5m.

- `AUCTION_INTERVAL`
  - Usado para computar o tempo de finalização do leilao, para decidir se uma oferta deve ser aceita ou não.
  - Se `AUCTION_DURATION` não for preenchida, o leilão irá encerrar instantaneamente.

## Testes

O comportamento de auto fechamneto do leilão pode ser observado pelos testes de integração que utilizam MongoDB com Testcontainers 

```bash
go test ./...
```