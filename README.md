# Gyarb_1

Gyarb_1 is the backend for a completed school research project comparing the
accuracy, repeatability, token use, price, and latency of GPT-4.1 temperature
settings and GPT-5.6 Sol reasoning-effort settings on two Go programming tasks.

## Run locally

Place an OpenAI key in `GPT_KEY.txt` (never commit it), then run:

```sh
go run ./cmd/server
```

The backend listens on `:8080` and serves the saved 180-run result from
`data/180run_res/metering.jsonl`.

## Available API

- `GET /health`
- `GET /v1/studies/latest`
- `GET /v1/studies/active`

The displayed final report uses only task/configuration identifiers, model and
determinism setting, success status, accuracy points, tokens, estimated price,
latency, and Jaccard similarity.
