# GoTesting
Repository ini dibuat untuk belajar penggunaan unit testing di Golang.

Sumber materi utama diambil dari video berikut:
Link: [https://www.youtube.com/watch?v=t9QJPE5vwhs&list=PL-CtdCApEFH-0i9dzMzMzLw6FKVrFWv3QvQ&index=5](https://www.youtube.com/watch?v=t9QJPE5vwhs&list=PL-CtdCApEFH-0i9dzMzLw6FKVrFWv3QvQ&index=5)

## Tujuan
- Memahami struktur dan penulisan unit test di Go
- Mengenal cara menggunakan `testing` package
- Mempelajari `testify` untuk assert dan mocking
- Praktik table-driven tests, subtests, dan benchmark tests

## Ringkasan Materi
- `helper/helloworld.go`
  - Fungsi sederhana `HelloWorld` sebagai objek yang diuji.
- `helper/helloworld_test.go`
  - `TestMain` untuk setup/teardown sebelum/selesai running test.
  - `TestHelloWorld` untuk contoh dasar penulisan test dengan `t.Fatal`.
  - `TestHelloWorldAssertion` dan `TestHelloWorldRequire` untuk membandingkan `assert` dan `require` dari `testify`.
  - `TestSubTest` menunjukkan penggunaan subtests dengan `t.Run`.
  - `TestSkip` untuk contoh melewatkan test berdasarkan kondisi lingkungan.
  - `TestHelloWorldTable` sebagai contoh table-driven tests.
  - `BenchmarkHelloWorld`, `BenchmarkSubHelloWorld`, dan `BenchmarkHelloWorldTable` untuk benchmark performance.
- `service/category_service.go`
  - Implementasi service sederhana yang memanggil repository.
- `service/category_service_test.go`
  - Testing service dengan mock repository menggunakan `testify/mock`.
  - Contoh skenario `Category not found` dan `Category found`.
- `entity/Category/category.go`
  - Struktur data `Category` yang dipakai oleh service dan repository.

## Cara Menjalankan
Jalankan test untuk seluruh package:

```bash
go test ./...
```

Jalankan semua benchmark:

```bash
go test ./... -bench=.
```

Jalankan test tertentu:

```bash
go test ./... -run TestHelloWorldTable
```

## Catatan
Proyek ini fokus pada konsep dasar testing di Go, termasuk:
- penulisan test functions
- penggunaan assertion dan require
- subtests dan table-driven tests
- benchmark tests
- penggunaan mock untuk unit test service
