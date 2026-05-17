# PostgreSQL Transaction Lab

这是一组配合文章阅读的 Go + PostgreSQL 实验代码。

它不模拟复杂商城，只保留一个问题：同一件商品初始库存 10，同时来了 50 个扣库存请求，代码到底会不会超卖。

## 准备数据库

本项目不会自动读取 `.env` 文件。你可以直接导出环境变量：

```bash
export DATABASE_URL='postgres://postgres:postgres@127.0.0.1:5432/postgres?sslmode=disable'
```

如果不设置，代码默认使用上面的连接串。

初始化表：

```bash
go run ./cmd/setup
```

## 运行实验

错误写法：先读库存，再更新库存。

```bash
go run ./cmd/unsafe
```

悲观锁写法：`SELECT ... FOR UPDATE`。

```bash
go run ./cmd/for-update
```

更短的写法：单条条件 `UPDATE`。

```bash
go run ./cmd/atomic
```

死锁复现：两个事务用相反顺序锁两行。

```bash
go run ./cmd/deadlock
```

## 验证

```bash
go test ./...
go test -race ./...
go vet ./...
go build ./...
```
