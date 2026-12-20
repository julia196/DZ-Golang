# Movie service (catalog-service)

Сервис catalog-service синхронизирует фильмы с внешнего стенда, хранит их в PostgreSQL
и использует Redis для обратного индекса и кэша поисковых ответов. Предоставляет HTTP
и gRPC API, а также Swagger UI.

- HTTP: /load-movies, /last-movie, /search, /swagger/
- gRPC: MovieService
- Внешний стенд: MOVIE_BASE_URL (по умолчанию https://homeworksite.site)


## Структура проекта
  .
  ├── cmd/server/main.go            # точка входа
  ├── internal/                     # адаптеры, usecase, handler'ы, syncer, index
  ├── migrations/                   # SQL-миграции + goose embed
  ├── movie/                        # сгенерированный gRPC-код
  ├── k8s/                          # манифесты Kubernetes
  ├── Dockerfile
  ├── docker-compose.yml
  ├── go.mod
  └── README.txt

================================================================
1. ЗАПУСК ЧЕРЕЗ DOCKER COMPOSE
================================================================

Требования:
- Docker Engine + Docker Compose v2 (входит в Docker Desktop)
- Свободный порт 8080 на хосте (можно изменить через HTTP_PORT)

Запуск:
Из корня проекта одной командой:
    docker compose up --build

Compose поднимает три сервиса:
- catalog-service — приложение (собирается из Dockerfile)
- postgres        — PostgreSQL 16
- redis           — Redis 7

При старте catalog-service:
1. Ждёт доступности PostgreSQL
2. Применяет SQL-миграции (goose)
3. Синхронизирует каталог со стенда
4. Строит обратный индекс в Redis
5. Начинает обслуживать HTTP (:8080) и gRPC (:9090)

Признак успешного старта в логах:
    HTTP server listening on :8080
    gRPC server listening on :9090
    sync: completed up to id=...
    index built: N movies, M word-relations
    background init and sync successful

Остановка:
    docker compose down           # остановить и удалить контейнеры (данные в volume сохраняются)
    docker compose down -v        # дополнительно удалить именованные volume

Адрес API (Compose):
    http://localhost:8080

Примеры:
    curl "http://localhost:8080/last-movie"
    curl "http://localhost:8080/search?q=Andrei"
    curl "http://localhost:8080/search?q=zzzznotfound"   
    curl "http://localhost:8080/load-movies?from=1&to=5"

Swagger UI: http://localhost:8080/swagger/


================================================================
2. ПЕРЕМЕННЫЕ ОКРУЖЕНИЯ
================================================================

  Переменная       Обязательна  По умолчанию                  Описание
  ---------------- ------------ ----------------------------- ------------------------------
  MOVIE_BASE_URL   нет          https://homeworksite.site     Базовый URL стенда
  HTTP_ADDR        нет          :8080                         Адрес HTTP-сервера
  GRPC_ADDR        нет          :9090                         Адрес gRPC-сервера
  DATABASE_URL     ДА           —                             DSN PostgreSQL
  REDIS_ADDR       нет          localhost:6379                Адрес Redis host:port

В Compose DATABASE_URL и REDIS_ADDR используют сетевые имена сервисов:
postgres:5432 и redis:6379.

Переопределить MOVIE_BASE_URL при запуске Compose можно так:

  Linux/macOS:
    MOVIE_BASE_URL="https://other-stand" docker compose up --build

  PowerShell:
    $env:MOVIE_BASE_URL = "https://other-stand"
    docker compose up --build

Или положить рядом с docker-compose.yml файл .env с нужным значением


================================================================
3. ЗАПУСК В KUBERNETES (DOCKER DESKTOP)
================================================================

Предварительно:
Включить Kubernetes: Docker Desktop -> Settings -> Kubernetes ->
Enable Kubernetes -> Apply & restart. Дождаться статуса "Kubernetes running".

Проверить контекст:
    kubectl config current-context

Собрать образ локально:
    docker build -t catalog-service:dev .

Манифесты:
В каталоге k8s/:

  Файл                       Содержимое
  -------------------------- --------------------------------------------------
  namespace.yaml             Namespace movie
  secret.yaml                Secret catalog-secret (DATABASE_URL, POSTGRES_PASSWORD)
  configmap.yaml             ConfigMap catalog-config (MOVIE_BASE_URL, HTTP_ADDR,
                             REDIS_ADDR, GRPC_ADDR, POSTGRES_USER, POSTGRES_DB)
  postgres.yaml              Deployment + Service postgres
  redis.yaml                 Deployment + Service redis
  catalog-deployment.yaml    Deployment catalog-service (replicas: 2, probes,
                             requests/limits)
  catalog-service.yaml       Service catalog-service (NodePort 30080)

ConfigMap и Secret подключены к Deployment через envFrom. Secret хранит
чувствительные значения, ConfigMap — остальные настройки.

Применение манифестов:
    kubectl apply -f k8s/namespace.yaml
    kubectl apply -f k8s/

Проверить, что поднялись две реплики приложения и по одному поду
Postgres/Redis:
    kubectl -n movie get pods

Ожидаемо:

    NAME                               READY   STATUS    RESTARTS   AGE
    catalog-service-xxxxxxxxxx-aaaaa   1/1     Running   0          1m
    catalog-service-xxxxxxxxxx-bbbbb   1/1     Running   0          1m
    postgres-xxxxxxxxxx-ccccc          1/1     Running   0          1m
    redis-xxxxxxxxxx-ddddd             1/1     Running   0          1m

Проверить, что Service балансирует на обе реплики:
    kubectl -n movie get endpoints catalog-service

Ожидаемо два адреса, например:

    NAME              ENDPOINTS                         AGE
    catalog-service   10.244.0.7:8080,10.244.0.8:8080   1m

Изменение числа реплик:
    kubectl -n movie scale deployment catalog-service --replicas=3
    kubectl -n movie get pods -l app=catalog-service -w

Вернуть обратно:
    kubectl -n movie scale deployment catalog-service --replicas=2

Удаление:
    kubectl delete namespace movie
    # или
    kubectl delete -f k8s/


================================================================
4. ПРИМЕР УСПЕШНОГО ЗАПРОСА ПРИ ДВУХ ГОТОВЫХ РЕПЛИКАХ
================================================================

    $ kubectl -n movie get pods -l app=catalog-service
    NAME                               READY   STATUS    RESTARTS   AGE
    catalog-service-6889994858-2t6js   1/1     Running   0          3m
    catalog-service-6889994858-cbf69   1/1     Running   0          3m

    $ kubectl -n movie get endpoints catalog-service
    NAME              ENDPOINTS                         AGE
    catalog-service   10.244.0.7:8080,10.244.0.8:8080   3m

    $ kubectl -n movie port-forward svc/catalog-service 30080:8080 &
    Forwarding from 127.0.0.1:30080 -> 8080

    $ curl -s "http://localhost:30080/search?q=Andrei+Tarkovsky"
    [{"id":770,"title":"Stalker","year":1979,"director":"Andrei Tarkovsky", ...},
     {"id":2345,"title":"Andrei Rublev","year":1966,"director":"Andrei Tarkovsky", ...},
     ...]


================================================================
5. ПОИСК И КЭШ
================================================================

- При старте сервис выгружает все фильмы из PostgreSQL и строит обратный
  индекс в Redis.
- Ключи индекса: index:<слово> -> Redis Set с ID фильмов.
- Слова приводятся к нижнему регистру, разбиваются по не-алфавитно-цифровым
  символам.
- Ответы /search кэшируются с префиксом cache:search:<запрос>, TTL 3600 сек.
- При перестроении индекса старый кэш поисковых ответов удаляется.