# go-musthave-metrics-tpl

Шаблон репозитория для трека «Сервер сбора метрик и алертинга».

## Начало работы

1. Склонируйте репозиторий в любую подходящую директорию на вашем компьютере.
2. В корне репозитория выполните команду `go mod init <name>` (где `<name>` — адрес вашего репозитория на GitHub без префикса `https://`) для создания модуля.

## Обновление шаблона

Чтобы иметь возможность получать обновления автотестов и других частей шаблона, выполните команду:

```
git remote add -m v2 template https://github.com/Yandex-Practicum/go-musthave-metrics-tpl.git
```

Для обновления кода автотестов выполните команду:

```
git fetch template && git checkout template/v2 .github
```

Затем добавьте полученные изменения в свой репозиторий.

## Запуск автотестов

Для успешного запуска автотестов называйте ветки `iter<number>`, где `<number>` — порядковый номер инкремента. Например, в ветке с названием `iter4` запустятся автотесты для инкрементов с первого по четвёртый.

При мёрже ветки с инкрементом в основную ветку `main` будут запускаться все автотесты.

Подробнее про локальный и автоматический запуск читайте в [README автотестов](https://github.com/Yandex-Practicum/go-autotests).

## Структура проекта

Приведённая в этом репозитории структура проекта является рекомендуемой, но не обязательной.

Это лишь пример организации кода, который поможет вам в реализации сервиса.

При необходимости можно вносить изменения в структуру проекта, использовать любые библиотеки и предпочитаемые структурные паттерны организации кода приложения, например:
- **DDD** (Domain-Driven Design)
- **Clean Architecture**
- **Hexagonal Architecture**
- **Layered Architecture**

## Генерация методов Reset

Утилита `cmd/reset` обходит пакеты проекта и для каждой структуры с комментарием `// generate:reset` создаёт метод `Reset()`. Методы одного пакета записываются в файл `reset.gen.go` этого пакета.

```bash
go run ./cmd/reset
```

## Пул объектов

Пакет `internal/pool` содержит generic-пул `Pool` для повторного использования объектов с методом `Reset()`. `Get` выдаёт свободный объект или создаёт новый, `Put` сбрасывает объект и возвращает его в пул.

```go
p := pool.New(func() *model.Metrics { return new(model.Metrics) })

m := p.Get()
defer p.Put(m)
```

## Информация о сборке

При запуске сервер и агент выводят в stdout версию, дату и коммит сборки. Значения задаются при компиляции через `-ldflags`. Для незаданных значений выводится `N/A`.

```bash
go build -ldflags "-X main.buildVersion=v1.0.0 -X main.buildDate=2026-12-30 -X main.buildCommit=$(git rev-parse --short HEAD)" -o cmd/server/server ./cmd/server
```

```text
Build version: v1.0.0
Build date: 2026-12-30
Build commit: 5f7494c
```

## Бенчмарки

Бенчмарки измеряют скорость ключевых операций агента и сервера:

```bash
go test -run=^$ -bench=. -benchmem ./internal/server/storage/ ./internal/server/handler/ ./internal/hash/ ./internal/compress/ ./internal/agent/model/ ./internal/agent/service/
```

Покрыты обновление и чтение метрик в памяти, JSON-обработчики, пакетный `/updates`, HTML-список, HMAC-подпись, gzip-сжатие, снимок метрик агента и сбор runtime-метрик.

## Профилирование памяти

Профили снимались с работающего сервера во время нагрузки. Эндпоинты pprof доступны по `/debug/pprof/`. Базовый профиль сохранён в `profiles/base.pprof`, повторный после оптимизации — в `profiles/result.pprof`.

Сервер запускался с хранением в памяти, без файла и базы:

```bash
FILE_STORAGE_PATH= RESTORE=false ADDRESS=localhost:18080 LOG_LEVEL=error ./cmd/server/server
```

Нагрузка подавалась параллельными запросами `/updates/`, `/update`, `/value` и `/` с непустым набором gauge/counter. Профиль аллокаций снимался командой:

```bash
curl -o profiles/base.pprof http://127.0.0.1:18080/debug/pprof/allocs
```

По профилю `base.pprof` команды `top`, `list` и `peek` показали основные источники аллокаций:

- `compress/flate.NewWriter` создавал новый gzip/flate writer почти на каждый сжатый ответ;
- `html/template` на странице `/` давал много аллокаций через reflection;
- `MemStorage.UpdateBatch` выделял новые указатели для каждой метрики;
- сбор runtime-метрик агента создавал промежуточную map на каждый опрос.

После оптимизации gzip writer/reader и буферы переиспользуются через `sync.Pool`, HTML-страница пишется без `html/template`, JSON-ответ кодируется сразу в `ResponseWriter`, а batch переиспользует указатели входных метрик.

Проверка:

```bash
go tool pprof -top -diff_base=profiles/base.pprof profiles/result.pprof
```

Отрицательные значения означают, что объём аллокаций уменьшился:

```text
File: server.exe
Build ID: D:\Обучение\GoLang\Practicum\Sprint1\go-musthave-metrics-tpl\cmd\server\server.exe2026-12-30 19:57:06.6000357 +0300 MSK
Type: alloc_space
Time: 2026-12-30 19:56:53 MSK
Showing nodes accounting for -178215.73MB, 95.07% of 187464.09MB total
Dropped 186 nodes (cum <= 937.32MB)
      flat  flat%   sum%        cum   cum%
-59137.71MB 31.55% 31.55% -106333.31MB 56.72%  compress/flate.NewWriter (inline)
-36143.30MB 19.28% 50.83% -36143.30MB 19.28%  compress/flate.(*fastGen).reset
-35868.28MB 19.13% 69.96% -35868.28MB 19.13%  compress/flate.(*fastGen).addBlock
-30393.79MB 16.21% 86.17% -30393.79MB 16.21%  compress/flate.newFastEnc (inline)
-14410.79MB  7.69% 93.86% -47195.60MB 25.18%  compress/flate.(*compressor).init
-2054.57MB  1.10% 94.96% -2054.57MB  1.10%  compress/flate.newHuffmanEncoder (inline)
 -336.95MB  0.18% 95.14% -2391.02MB  1.28%  compress/flate.newHuffmanBitWriter
 -326.51MB  0.17% 95.31% -1734.04MB  0.92%  reflect.Value.call
  292.14MB  0.16% 95.15% -27597.21MB 14.72%  go-musthave-metrics-tpl/internal/server/handler.Index.func1
   75.53MB  0.04% 95.11% -178690.59MB 95.32%  go-musthave-metrics-tpl/internal/server/middleware.RequestLogger.func1.1
      45MB 0.024% 95.09%  2346.43MB  1.25%  github.com/mailru/easyjson.MarshalToWriter
      15MB 0.008% 95.08%  2197.91MB  1.17%  github.com/mailru/easyjson/buffer.(*Buffer).DumpTo
   10.50MB 0.0056% 95.08% -26267.24MB 14.01%  go-musthave-metrics-tpl/internal/server/handler.UpdateJSON.func1
       9MB 0.0048% 95.07% -178768.62MB 95.36%  go-musthave-metrics-tpl/internal/server/middleware.Gzip.func1
   -8.50MB 0.0045% 95.08% -29417.34MB 15.69%  text/template.(*Template).execute
       7MB 0.0037% 95.07% -26613.28MB 14.20%  go-musthave-metrics-tpl/internal/server/handler.ValueJSON.func1
       7MB 0.0037% 95.07% -26371.33MB 14.07%  go-musthave-metrics-tpl/internal/server/handler.Updates.func1
    5.50MB 0.0029% 95.07% -178638.50MB 95.29%  net/http.(*conn).serve
      -2MB 0.0011% 95.07% -1809.81MB  0.97%  text/template.(*state).walkRange
         0     0% 95.07% -72012.09MB 38.41%  compress/flate.(*Writer).Close (inline)
         0     0% 95.07% -72012.09MB 38.41%  compress/flate.(*compressor).close
         0     0% 95.07% -72012.09MB 38.41%  compress/flate.(*compressor).deflateFast
         0     0% 95.07% -35868.28MB 19.13%  compress/flate.(*fastEncL1).encode
         0     0% 95.07% -72012.09MB 38.41%  compress/gzip.(*Writer).Close
         0     0% 95.07% -106333.31MB 56.72%  compress/gzip.(*Writer).Write
         0     0% 95.07% -178655.83MB 95.30%  github.com/go-chi/chi/v5.(*Mux).ServeHTTP
         0     0% 95.07% -106849.56MB 57.00%  github.com/go-chi/chi/v5.(*Mux).routeHTTP
         0     0% 95.07%  2197.91MB  1.17%  github.com/mailru/easyjson/jwriter.(*Writer).DumpTo (inline)
         0     0% 95.07% -79483.94MB 42.40%  go-musthave-metrics-tpl/internal/server/handler.writeJSON
         0     0% 95.07% -72011.09MB 38.41%  go-musthave-metrics-tpl/internal/server/middleware.(*compressWriter).Close
         0     0% 95.07% -106306.30MB 56.71%  go-musthave-metrics-tpl/internal/server/middleware.(*compressWriter).Write
         0     0% 95.07% -29417.84MB 15.69%  html/template.(*Template).Execute
         0     0% 95.07%  2182.91MB  1.16%  net.(*Buffers).WriteTo
         0     0% 95.07% -178690.59MB 95.32%  net/http.HandlerFunc.ServeHTTP
         0     0% 95.07% -178655.83MB 95.30%  net/http.serverHandler.ServeHTTP
         0     0% 95.07% -1734.04MB  0.92%  reflect.Value.Call
         0     0% 95.07% -29417.34MB 15.69%  text/template.(*Template).Execute (inline)
         0     0% 95.07% -1734.04MB  0.92%  text/template.(*state).evalCall
         0     0% 95.07% -1734.04MB  0.92%  text/template.(*state).evalCommand
         0     0% 95.07% -1734.04MB  0.92%  text/template.(*state).evalFunction
         0     0% 95.07% -1734.04MB  0.92%  text/template.(*state).evalPipeline
         0     0% 95.07% -29408.84MB 15.69%  text/template.(*state).walk
         0     0% 95.07% -1807.81MB  0.96%  text/template.(*state).walkRange.func2
         0     0% 95.07% -1734.04MB  0.92%  text/template.safeCall
```
