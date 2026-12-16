# 💰 CashLog API

<p align="center">
  <img alt="Go Version" src="https://img.shields.io/badge/Go-1.25-00ADD8?style=flat-square&logo=go">
  <img alt="Framework" src="https://img.shields.io/badge/Framework-Fiber-00ACD7?style=flat-square">
  <img alt="License" src="https://img.shields.io/badge/License-MIT-yellow.svg?style=flat-square">
  <img alt="Build" src="https://img.shields.io/github/actions/workflow/status/Jaruvat303/cashlog-api/ci-cd.yml?branch=main&style=flat-square&label=CI%2FCD">
  <img alt="Docker" src="https://img.shields.io/badge/Docker-Ready-2496ED?style=flat-square&logo=docker">
</p>

<p align="center">
  <b>Backend API สำหรับบันทึกรายรับ-รายจ่าย พร้อมระบบอ่านสลิปอัตโนมัติด้วย AI</b><br>
  เขียนด้วย Go ตามหลัก Clean Architecture — ออกแบบมาให้ maintain และ scale ได้จริงในระดับ production
</p>

<p align="center">
  🔗 <a href="https://cashlog-api-dev-501276653507.asia-southeast1.run.app/api/v1/transactions">Live Demo</a> •
  📄 <a href="https://cashlog-api-dev-501276653507.asia-southeast1.run.app/swagger/index.html">API Documentation (Swagger)</a> •
  🐳 <a href="#การติดตั้งและรัน">Setup Guide</a>
</p>

---

## ✨ จุดเด่นของโปรเจกต์

| | |
|---|---|
| 🏗️ **Clean Architecture** | แยก layer ชัดเจน (delivery / usecase / domain / repository) พร้อม standardized response DTO และ centralized error handler ทำให้โค้ด testable และขยายต่อได้ง่าย |
| 🤖 **AI-Powered OCR** | ใช้ Gemini AI อ่านข้อมูลจากภาพสลิปโดยอัตโนมัติ ลดการกรอกข้อมูลด้วยมือ |
| ⚙️ **Production-Grade DevOps** | มี CI/CD pipeline ผ่าน GitHub Actions, multi-stage Dockerfile, pre-commit hooks และ unit test ครอบคลุม business logic หลัก |

---

## 📐 สถาปัตยกรรมระบบ

```mermaid
flowchart TD
    Client["Client / Postman / Frontend"]

    subgraph API["CashLog API (Go + Fiber)"]
        Router["Router + Middleware<br/>(CORS, Logger, Recover, Timezone)"]
        Handler["HTTP Handler (v1)"]
        Usecase["Usecase Layer<br/>(Business Logic)"]
        RepoPG["Repository<br/>(PostgreSQL / GORM)"]
        RepoRedis["Repository<br/>(Redis Cache)"]
        Gemini["Gemini Client<br/>(Slip Scanner)"]
    end

    DB[("PostgreSQL")]
    Cache[("Redis")]
    AI["Gemini AI API"]

    Client --> Router --> Handler --> Usecase
    Usecase --> RepoPG --> DB
    Usecase --> RepoRedis --> Cache
    Usecase --> Gemini --> AI
```

### Flow: อัปโหลดสลิป → บันทึกธุรกรรมอัตโนมัติ

```mermaid
sequenceDiagram
    participant U as User
    participant H as Handler
    participant G as Gemini Client
    participant UC as Usecase
    participant DB as PostgreSQL
    participant R as Redis

    U->>H: POST /api/v1/transactions/upload-slip (image + local_image_name)
    H->>UC: SyncTransaction (เช็ค Redis/DB ซ้ำ + In-Flight Lock)
    UC->>G: ส่งภาพสลิปให้ Gemini อ่านข้อมูล (THB/USD + Dime!)
    G-->>UC: คืนข้อมูล (ยอด, สกุล, เรต, ผู้โอน/รับ, บัญชี, เวลา)
    UC->>DB: บันทึกธุรกรรม (แปลงเป็น THB + Note หากเป็น USD)
    UC->>R: บันทึก file cache + ล้างแคชแดชบอร์ดรายเดือน/รายปี
    UC-->>U: ตอบกลับ Transaction ที่บันทึกสำเร็จ
```

---

## 🚀 ฟีเจอร์หลัก

- 📷 อัปโหลดภาพสลิปแล้วให้ระบบอ่านข้อมูลอัตโนมัติด้วย Gemini AI พร้อมจำแนกประเภทธุรกรรม (`income`/`expense`/`transfer`) ด้วย `OWNER_NAME_ALIASES` (BR-1) และจับคู่บัญชีอัตโนมัติ (BR-2)
- 💱 รองรับสลิป Dime! หลายสกุลเงิน (หุ้นสหรัฐ USD, ทองคำ THB, หุ้นไทย DR) พร้อมแปลง `USD → THB` อัตโนมัติผ่าน Frankfurter API (Redis cache รายวัน + fallback rate) และบันทึกยอดเดิมลง `Note`
- 🛡️ ป้องกันการบันทึกสลิปซ้ำ 3 ชั้น (Redis file cache + DB fallback & Partial Unique Index + Redis `SETNX` in-flight lock)
- 💵 บันทึกธุรกรรมรายรับ/รายจ่าย/โอนย้าย (`transfer`) แบบ manual และแปลงประเภทธุรกรรมผ่าน `PATCH` (ADR-0001)
- 📅 ดึงประวัติรายการธุรกรรมตามเดือน/ปี, สรุปยอดรายเดือน/รายปี และแนวโน้มกราฟแท่ง (`/transactions/trend`)
- 🏦 จัดการบัญชี (`accounts`) และหมวดหมู่ (`categories` พร้อม `icon_key` และ `color_hex`)
- 🔐 ระบบยืนยันตัวตนด้วย `X-API-Key` เฉพาะ `/api/v1` พร้อม Rate Limiting (`60 req/60s` ทั่วไป, `10 req/60s` สำหรับ `/upload-slip`)
- ⚡ ระบบแคชสรุปแดชบอร์ดด้วย Redis เพื่อลดโหลดฐานข้อมูล
- ❤️ Health check, metrics และ Swagger UI endpoint สำหรับตรวจสอบสถานะระบบ

---

## 🛠️ เทคโนโลยีที่ใช้

| Layer | Technology |
|---|---|
| Language | Go |
| Web Framework | Fiber |
| ORM | GORM |
| Database | PostgreSQL |
| Cache | Redis |
| AI OCR | Gemini AI (Google GenAI) |
| Logger | Zap |
| Validation | go-playground/validator |
| API Docs | Swagger / OpenAPI |
| Container | Docker / Docker Compose |
| CI/CD | GitHub Actions |
| Testing | Go testing + testify |

---

## 📂 โครงสร้างโฟลเดอร์

```
cmd/
├── api/             entry point ของแอปพลิเคชันและการเชื่อมต่อ dependency
└── config/          โหลดค่าการตั้งค่าจาก environment / .env

internal/
├── delivery/http/
│   ├── router/      route และ rate limit / auth grouping
│   ├── middleware/  Auth (X-API-Key), Rate Limit, Error Handler, CORS, Logger, Recover, Timezone
│   └── v1/
│       ├── handler/ HTTP handlers (transaction, category, account, health)
│       └── dto/     DTO สำหรับ request payload validation และ response mapping
├── domain/          entity, business errors และ repository/provider interfaces
├── usecase/         business logic (transaction, classification, currency, trend, category, account)
├── repository/
│   ├── postgres/    repository implementation ด้วย GORM + DB error mapping
│   └── redis/       repository implementation สำหรับ Redis cache และ in-flight lock
└── infrastructure/
    ├── fx/          FX rate provider (Frankfurter API + Redis cache + fallback)
    └── gemini/      Gemini AI client และ slip scanner

pkg/
├── database/        init database, migrate, seed data
├── logger/          wrapper สำหรับ Zap logger
├── timeutil/        helper ฟังก์ชันวันที่/เวลา
└── validate/        wrapper สำหรับ validation

docker-compose.yml    รัน API + Redis
Dockerfile            multi-stage build สำหรับ production image
```

---

## ⚙️ การติดตั้งและรัน

### 1. เตรียม environment

สร้างไฟล์ `.env` ที่ root โปรเจกต์:

```env
APP_ENV=development
PORT=8080
API_KEY=your-secret-api-key
OWNER_NAME_ALIASES=["your-en-name","ชื่อไทยของคุณ"]
DB_URL=postgres://user:password@host:5432/dbname?sslmode=disable
DB_MAX_IDEL_CONNS=10
DB_MAX_OPEN_CONNS=100
DB_CONN_MAX_LIFETIME=30m
REDIS_URL=redis://default:password@localhost:6379/0
GOOGLE_CLOUD_PROJECT=your-gcp-project-id
GEMINI_API_KEY=your-gemini-api-key
MODEL_NAME=gemini-3.5-flash-lite
FX_FALLBACK_USD_THB=34.0
```

ถ้าต้องการใช้งาน Gemini API ผ่าน Google Cloud ให้เตรียมไฟล์ `google-credentials.json` วางไว้ที่ root โปรเจกต์ด้วย

### 2. รันด้วย Docker Compose (แนะนำ)

```bash
docker compose up --build
```

API จะพร้อมใช้งานที่ `http://localhost:8080`

### 3. รันด้วย Go โดยตรง

```bash
go mod download
go run ./cmd/api/main.go
```

### 4. รัน tests

```bash
go test ./... -v -cover
```

---

## 📡 API Endpoints

> ทุก endpoint ภายใต้ `/api/v1/*` ต้องส่ง header `X-API-Key` (ยกเว้น `/health`, `/metrics`, `/swagger/*`)

| Method | Endpoint | คำอธิบาย |
|---|---|---|
| GET | `/health` | ตรวจสอบสถานะระบบ (Postgres + Redis) |
| GET | `/metrics` | ดู metrics ของ Fiber app |
| GET | `/swagger/*` | เปิดเอกสาร Swagger UI |
| GET | `/api/v1/transactions` | ดึงประวัติรายการธุรกรรมตามเดือน/ปี |
| GET | `/api/v1/transactions/summary` | ดูสรุปยอดรายรับ/รายจ่ายรายเดือนหรือรายปี |
| GET | `/api/v1/transactions/trend` | ดูแนวโน้มรายรับ/รายจ่ายรายเดือนหรือรายปีสำหรับกราฟแท่ง |
| POST | `/api/v1/transactions` | สร้างธุรกรรม `income`/`expense` แบบ manual |
| POST | `/api/v1/transactions/transfer` | สร้างธุรกรรม `transfer` ระหว่าง 2 บัญชี |
| POST | `/api/v1/transactions/upload-slip` | อัปโหลดภาพสลิปเพื่ออ่าน OCR และบันทึกอัตโนมัติ (`10 req/60s`) |
| PATCH | `/api/v1/transactions/:id` | แก้ไขรายการธุรกรรม (รองรับแปลง `transaction_type` ตาม ADR-0001) |
| DELETE | `/api/v1/transactions/:id` | ลบรายการธุรกรรม |
| POST | `/api/v1/categories` | สร้างหมวดหมู่ใหม่ |
| GET | `/api/v1/categories?type=expense` | ดึงหมวดหมู่ตามประเภท `expense` หรือ `income` |
| PATCH | `/api/v1/categories/:id` | แก้ไขหมวดหมู่ (`name`, `icon_key`, `color_hex`) |
| DELETE | `/api/v1/categories/:id` | ลบหมวดหมู่ |
| POST | `/api/v1/accounts` | สร้างบัญชีใหม่ |
| GET | `/api/v1/accounts` | ดึงรายการบัญชีที่ใช้งานอยู่ (`is_active=true`) |
| PATCH | `/api/v1/accounts/:id` | แก้ไขข้อมูลบัญชีและ `matching_keywords` |
| DELETE | `/api/v1/accounts/:id` | ปิดใช้งาน/ลบบัญชี |

📄 API spec แบบเต็มดูได้ที่ [Swagger UI](https://cashlog-api-dev-501276653507.asia-southeast1.run.app/swagger/index.html)

---

## 🔄 CI/CD Pipeline

โปรเจกต์นี้มี GitHub Actions pipeline ที่รันอัตโนมัติทุกครั้งที่ push/PR ไปที่ `main`:

- ✅ Lint & format check
- ✅ Unit test + coverage report
- ✅ Build Docker image (multi-stage)
- ✅ Deploy อัตโนมัติเมื่อผ่านทุกขั้นตอน

ดู workflow ได้ที่ [`.github/workflows/ci-cd.yml`](.github/workflows/ci-cd.yml)

---

## 📝 License

โปรเจกต์นี้เผยแพร่ภายใต้ [MIT License](LICENSE)

---

## 👤 ผู้พัฒนา

**Jaruvat** — Senior API Designer
📫 GitHub: [@Jaruvat303](https://github.com/Jaruvat303)
