# Звіт: Практична робота № 7

**Предмет:** Розробка застосуквань клієнт-серверної архітектури  
**Тема:** Міжсервісна взаємодія через gRPC  
**Репозиторій:** `Lab7-client-server`  
**Виконано:** Рівень 1 (базовий). Streaming RPC, interceptor'и, metadata автентифікація й Рівень 3 не виконувалися.

## 1. Що зроблено

Описано Protobuf-контракт (`media.proto`), згенеровано Go-код і реалізовано
gRPC-сервіс обробки медіа з двома unary-методами. Клієнт — консольний Go-застосунок.

| RPC | Опис |
|---|---|
| `SubmitJob` | Створення завдання → статус `QUEUED` |
| `GetJobStatus` | Отримання статусу та прогресу (0%) |
| невідомий ID | `NotFound` |

## 2. Структура

```text
lab7/
├── proto/              # media.proto + згенеровані media.pb.go, media_grpc.pb.go
├── server/cmd/server/  # gRPC-сервер (:50051)
├── client/cmd/client/  # консольний клієнт
└── web/README.md       # чому браузер не може викликати gRPC напряму
```

## 3. Запуск

```powershell
$env:GOTOOLCHAIN = 'go1.24.6'
go run ./server/cmd/server
# в іншому терміналі:
go run ./client/cmd/client
```

Генерація контракту (за потреби):

```powershell
protoc --go_out=. --go_opt=paths=source_relative `
       --go-grpc_out=. --go-grpc_opt=paths=source_relative proto/media.proto
```

## 4. Перевірка (фактичні результати)

- `protoc` **libprotoc 29.3**; плагіни `protoc-gen-go v1.36.6`,
  `protoc-gen-go-grpc v1.5.1`; `go build ./...` — exit 0.
- `SubmitJob` → статус `QUEUED`; `GetJobStatus` → прогрес `0%`;
  запит з невідомим ID → `NotFound`. Клієнт завершився з exit code 0.

## 5. Примітки

Браузери не можуть викликати gRPC напряму (потрібен grpc-web/Envoy або BFF),
тому в `web/` свідомо немає HTML — це пояснено в `web/README.md`.
Тестування виконувалося консольним клієнтом і `grpcurl`-сумісним контрактом.

Повний текст завдання — у [ASSIGNMENT.md](ASSIGNMENT.md), деталі — у
[IMPLEMENTATION.md](IMPLEMENTATION.md).
