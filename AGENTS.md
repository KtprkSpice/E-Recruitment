# AGENTS.md

## Project
Aplikasi e-recruitment (HRIS menyusul, jangan dikerjakan dulu).
Tujuan utama: **belajar**, terutama Go.

Scope: auth pelamar/HR, kelola lowongan, lamar + upload CV,
status seleksi (screening, interview, accepted, rejected), email notifikasi.

## Stack
- Backend: Go, chi, database/sql + go-sql-driver/mysql, scs (session), bcrypt
- Database: MySQL
- Frontend: React, TypeScript (strict), Vite, Tailwind, react-router
- Jangan tambah dependency (termasuk Gin, GORM) tanpa persetujuan saya.

## Struktur folder
```
.
├── AGENTS.md
├── backend/
│   ├── cmd/api/main.go     # setup config, DB, router
│   ├── internal/
│   │   ├── handler/        # request, validasi format, response
│   │   ├── service/        # aturan bisnis
│   │   ├── repository/     # query SQL saja
│   │   ├── middleware/     # auth dan role
│   │   └── model/          # struct domain
│   ├── migrations/         # file .sql berurutan
│   └── uploads/            # CV, masuk .gitignore
└── frontend/
    └── src/
        ├── api/            # semua pemanggilan API
        ├── components/     # komponen yang dipakai ulang
        ├── pages/          # satu file per halaman
        └── types/          # tipe request/response
```

## Aturan kode
- Alur: handler -> service -> repository. Handler tidak boleh menulis SQL.
- SQL selalu pakai placeholder `?`, jangan gabung string.
- Error Go harus ditangani, jangan dibuang dengan `_`.
- Jangan pakai `any` di TypeScript.
- Jangan buat interface atau folder baru sebelum dibutuhkan.
- Rahasia ada di `.env` (jangan di-commit).
- CV hanya PDF, batasi ukuran, ganti nama file, dan hanya bisa diunduh pemiliknya atau HR.

## Cara bekerja
- Jelaskan rencana singkat sebelum mengubah kode.
- Kerjakan satu fitur kecil per langkah.
- Karena saya sedang belajar Go, jelaskan alasannya, jangan hanya menulis kode.
- Kalau permintaan saya janggal atau berisiko, katakan terus terang.

## Perintah
- Backend: `cd backend && go run ./cmd/api`
- Test: `cd backend && go test ./...`
- Frontend: `cd frontend && npm run dev`
