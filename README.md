# Rate Limiter

Desafio em Go para limitar requisições por IP ou por token, usando Redis como persistência.

Se o header `API_KEY` estiver presente, a regra do token tem prioridade sobre a regra do IP.

## Como rodar

```bash
docker compose up --build
```

A aplicação sobe na porta `8080`.

## Como testar

```bash
docker compose run --rm app go test ./... -count=1 -v
```

## Exemplo rápido

Sem token:

```bash
curl http://localhost:8080/
```

Com token:

```bash
curl -H "API_KEY: vip-token" http://localhost:8080/
```

Quando o limite é excedido, a resposta é:

- Status `429`
- Body `you have reached the maximum number of requests or actions allowed within a certain time frame`

## Configuração

O projeto usa o arquivo `.env` na raiz.

Variáveis principais:

- `SERVER_PORT`: porta da aplicação
- `RATE_LIMIT_WINDOW`: janela do rate limit
- `RATE_LIMIT_IP_REQUESTS_PER_SECOND`: limite por IP
- `RATE_LIMIT_IP_BLOCK_DURATION`: tempo de bloqueio por IP
- `RATE_LIMIT_TOKEN_REQUESTS_PER_SECOND`: limite padrão por token
- `RATE_LIMIT_TOKEN_BLOCK_DURATION`: tempo de bloqueio padrão por token
- `RATE_LIMIT_TOKEN_RULES`: regras específicas no formato `token:limite[:bloqueio]`
- `REDIS_ADDR`: endereço do Redis
- `REDIS_PASSWORD`: senha do Redis
- `REDIS_DB`: banco do Redis
- `REDIS_KEY_PREFIX`: prefixo das chaves

Exemplo:

```env
RATE_LIMIT_IP_REQUESTS_PER_SECOND=10
RATE_LIMIT_IP_BLOCK_DURATION=5m
RATE_LIMIT_TOKEN_REQUESTS_PER_SECOND=10
RATE_LIMIT_TOKEN_BLOCK_DURATION=5m
RATE_LIMIT_TOKEN_RULES=vip-token:100:5m
```

## Regras

- Sem `API_KEY`, o controle é por IP
- Com `API_KEY`, o controle é por token
- Se existir regra específica para o token, ela sobrescreve a regra do IP
- Ao exceder o limite, o IP ou token fica bloqueado pelo tempo configurado

## Estrutura

- `cmd/api`: inicialização da aplicação
- `internal/config`: leitura das variáveis de ambiente
- `internal/limiter`: regra de negócio e persistência
- `internal/middleware`: middleware HTTP

## Persistência

A regra de negócio usa a interface `Store`.

Implementações atuais:

- `RedisStore`: usada pela aplicação
- `MemoryStore`: usada nos testes

Se for preciso trocar o Redis no futuro, basta criar outra implementação da interface `Store`.
