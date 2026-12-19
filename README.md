# Автомобили и заказы

![CI](https://github.com/Timurkrm/devops-cars/actions/workflows/ci.yml/badge.svg)

Учебный микросервис на Go kit с HTTP, gRPC и двумя реализациями хранилища.

Локальный запуск из этой папки в Go 1.21 или 1.22

```bash
go test ./...
go test -bench=. -benchmem -count=5 .
go run .
```

По умолчанию данные в памяти. HTTP слушает 127.0.0.1:8080, gRPC с reflection слушает 127.0.0.1:9090. В другом терминале выполните bash check.sh. Для gRPC нужен grpcurl. Протокол и готовый сгенерированный код находятся в pb.

Для PostgreSQL скопируйте .env.example в .env, задайте случайный буквенно-цифровой пароль, выполните docker compose up -d --build. В конфигурации используются учебные образы. Не публикуйте .env и вывод config с паролем.
