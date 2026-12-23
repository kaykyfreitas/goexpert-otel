# Clima por CEP com Observabilidade

Sistema distribuído em Go que consulta o clima de uma cidade a partir do CEP. O Serviço A recebe e valida a requisição. O Serviço B busca a localização no ViaCEP, consulta a temperatura na WeatherAPI e devolve Celsius, Fahrenheit e Kelvin. Os dois serviços exportam traces com OpenTelemetry para um OTEL Collector, que envia os dados ao Zipkin.

## Executar

É necessário Docker, Docker Compose e uma chave da [WeatherAPI](https://www.weatherapi.com/).

```bash
cp .env.example .env
```

Preencha `WEATHER_API_KEY` no `.env` e suba o ambiente:

```bash
docker compose up --build
```

- Serviço A: `http://localhost:8080`
- Serviço B: `http://localhost:8081`
- Zipkin: `http://localhost:9411`
- OTEL Collector: portas `4317` (gRPC) e `4318` (HTTP)

## Consultar o clima

Envie um `POST` para o Serviço A com o CEP em string e 8 dígitos:

```bash
curl -sS -X POST http://localhost:8080/ \
  -H "Content-Type: application/json" \
  -d '{"cep":"01310100"}'
```

Resposta de sucesso (`200`):

```json
{
  "city": "São Paulo",
  "temp_C": 28.5,
  "temp_F": 83.3,
  "temp_K": 301.65
}
```

CEP inválido (`422`):

```bash
curl -sS -X POST http://localhost:8080/ \
  -H "Content-Type: application/json" \
  -d '{"cep":"123"}'
```

```
invalid zipcode
```

CEP com formato correto, mas inexistente (`404`):

```bash
curl -sS -X POST http://localhost:8080/ \
  -H "Content-Type: application/json" \
  -d '{"cep":"00000000"}'
```

```
can not find zipcode
```

## Visualizar os traces

1. Faça uma ou mais consultas no Serviço A.
2. Abra [http://localhost:9411](http://localhost:9411).
3. Clique em **Run Query**.

O trace mostra o fluxo `Request → Serviço A → Serviço B`. No Serviço B aparecem os spans manuais `BuscaCEP` (ViaCEP) e `BuscaTemperatura` (WeatherAPI).

## Testes

```bash
go test ./...
```
