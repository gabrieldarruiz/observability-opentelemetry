# Observability OpenTelemetry

Projeto em Go com dois microsserviços:

- `service-a`: recebe a requisição, valida o CEP e encaminha para o serviço B
- `service-b`: consulta cidade e temperatura e retorna o resultado final

O tracing distribuído é feito com OpenTelemetry, OTEL Collector e Zipkin.

## Subindo tudo

```bash
docker compose up --build
```

## Requisição no Serviço A

```bash
curl -X POST "http://localhost:8080/weather" \
  -H "Content-Type: application/json" \
  -d '{"cep":"29902555"}'
```

Resposta esperada:

```json
{"city":"Vitoria","temp_C":28.5,"temp_F":83.3,"temp_K":301.5}
```

## Zipkin

Depois de fazer a requisição no serviço A, acesse:

http://localhost:9411

No Zipkin será possível visualizar o fluxo completo entre:

- requisição HTTP no serviço A
- chamada do serviço A para o serviço B
- busca do CEP
- busca da temperatura

## Testes

```bash
go test ./... -count=1
```

## Observação sobre API de clima

O enunciado sugere ViaCEP e WeatherAPI. Neste projeto foi usado o Open-Meteo como API similar para simplificar a execução local sem depender de chave.
