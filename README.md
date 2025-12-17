Cara Menjalankan Aplikasi

1) Siapkan kebutuhan
- Go sudah terinstall
- MySQL sudah jalan

2) Buat database
Jalankan perintah berikut di MySQL client:

```sql
CREATE DATABASE IF NOT EXISTS article;
```

3) Set environment variable
Sesuaikan user/password MySQL kamu.

```bash
export PORT=8080
export GIN_MODE=debug
export MYSQL_DSN="root:password@tcp(127.0.0.1:3306)/article?parseTime=true&multiStatements=true"
```

4) Install dependency (sekali saja)
Di root project:

```bash
go mod tidy
```

5) Jalankan aplikasi
Di root project:

```bash
go run ./cmd/api
```

Server akan jalan di `http://localhost:8080`.