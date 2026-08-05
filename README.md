# gcmon

Небольшой сервис для просмотра статистики памяти и GC у Go-процесса. Метрики доступны в Prometheus-формате, профили — через стандартный `pprof`.

## Запуск

```bash
go run ./cmd/gcmon -addr :8080 -gc-percent 100
```

Примеры запросов:

```bash
curl localhost:8080/metrics
curl localhost:8080/gc-percent
curl -X POST 'localhost:8080/gc-percent?value=80'
```

Профиль heap можно открыть так:

```bash
go tool pprof http://localhost:8080/debug/pprof/heap
```

В `/metrics` выводятся текущая память, общее число аллокаций, количество сборок мусора, паузы GC и время последней сборки.

`gc-percent=-1` отключает автоматический GC. Для обычного запуска лучше использовать положительное значение.

Проверка:

```bash
go test ./...
go vet ./...
```
