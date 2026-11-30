# tutor-man — Backend Architecture

> สถานะ: Draft v1 (17 พ.ย. 2569) · ขอบเขต: `web-api` (Go + Fiber) · อ้างอิง: Requirement List (4 ต.ค. 2569), `db/tutor_platform.dbml`

## 1. หลักการ

สถาปัตยกรรมแบบ **Clean Architecture (Clean-lite)** ซึ่งเป็นหลักคิดเดียวกับ Hexagonal (Ports & Adapters)

**Dependency Rule:** ชั้นนอกรู้จักชั้นใน ชั้นในไม่รู้จักชั้นนอก

```mermaid
flowchart LR
    D[delivery/http<br/>Fiber handler, middleware] --> U[usecase<br/>กฎธุรกิจ]
    U --> DM[domain<br/>entity + interface]
    A[adapter<br/>postgres / redis / storage / security] -. implements .-> DM
    M[cli/commands/start.cmd.go<br/>composition root] --> D
    M --> U
    M --> A
```

กฎ 3 ข้อที่ต้องรักษาเสมอ

1. **interface (port) ประกาศที่ `domain`** ไม่ประกาศที่ฝั่ง adapter
2. **`domain` และ `usecase` ห้าม import** `pgx`, `radix`, `aws-sdk`, `fiber`, `jwt` ให้ผ่าน interface เท่านั้น (รวมถึง transaction ผ่าน `TxManager`)
3. **`delivery` เรียกได้แค่ `usecase`** ห้ามแตะ adapter/SQL/Redis โดยตรง

> ที่ตั้งใจ "ไม่ทำ" ในช่วง MVP: ยังไม่แยก entity ของ domain ออกจาก struct ที่ map กับแถว DB (ใช้ตัวเดียวกันก่อน) แยกเมื่อเริ่มเจ็บจริง

## 2. โครงโฟลเดอร์

```
web-api/
├─ cli/
│  ├─ main.go
│  └─ commands/start.cmd.go        # composition root: สร้าง adapter → usecase → handler
├─ src/
│  ├─ configs/                     # อ่าน .env เป็น struct
│  ├─ domain/                      # ไม่ import อะไรจากข้างนอก
│  │  ├─ shared/    tx.go          # interface TxManager
│  │  ├─ auth/      ports.go       # SessionStore, PasswordHasher, TokenIssuer
│  │  ├─ user/      user.go, repository.go
│  │  └─ course/    course.go, repository.go
│  ├─ usecase/
│  │  ├─ auth/      register, login, refresh, logout
│  │  ├─ user/      create, get, list, update, delete
│  │  └─ course/    create, get, list, update, archive/delete
│  ├─ adapter/
│  │  ├─ postgres/  db.go (DBTX + TxManager), user.postgres.go, course.postgres.go
│  │  ├─ redis/     session.redis.go, course.redis.go
│  │  ├─ storage/   s3.storage.go (S3-compatible)
│  │  └─ security/  password.argon2.go, token.jwt.go
│  └─ delivery/http/
│     ├─ router.go
│     ├─ middleware/ auth.go, rbac.go
│     └─ handler/    auth.handler.go, user.handler.go, course.handler.go  (+ DTO)
├─ pkg/                            # ตัวช่วยทั่วไปที่ไม่รู้จักธุรกิจ: logs, errs, utils, cache
├─ migrations/                     # SQL migration (goose)
├─ docs/ARCHITECTURE.md
├─ docker-compose.yml              # postgres, redis, minio
└─ .env.example
```

ชื่อไฟล์ใช้รูปแบบเดิมของโปรเจกต์: `<ชื่อ>.<ชั้น>.go`

## 3. หน้าที่ของแต่ละชั้น

| ชั้น | ทำ | ห้ามทำ |
|---|---|---|
| **domain** | entity, enum, interface (`UserRepository`, `SessionStore`, `TxManager`), error ของธุรกิจ | import library ภายนอก, มี SQL/HTTP |
| **usecase** | กฎธุรกิจ, ควบคุม transaction, ตัดสินใจใช้ cache, ตรวจสิทธิ์เชิงธุรกิจ (เช่น ติวเตอร์แก้ได้เฉพาะคอร์สของตัวเอง) | รู้จัก Fiber/pgx/redis |
| **adapter** | implement interface ของ domain: SQL, คำสั่ง Redis, S3, argon2, JWT | มีกฎธุรกิจ |
| **delivery/http** | แปลง request → input ของ usecase, validate รูปแบบ, แปลง error → HTTP status, middleware (auth, RBAC) | มี SQL / เรียก Redis ตรง ๆ |
| **cli (composition root)** | โหลด config, เชื่อมต่อ, ประกอบ dependency (ส่งผ่านตัวแปร ไม่ใช้ global) | มีกฎธุรกิจ |

## 4. Feature ใน MVP รอบแรก

| Feature | domain | usecase | adapter | endpoint |
|---|---|---|---|---|
| **auth** | ports ของ session/hash/token | register, login, refresh, logout | `session.redis`, `argon2`, `jwt` | `POST /api/v1/auth/{register,login,refresh,logout}` |
| **users** | entity `User`, `UserRepository` | CRUD, ห้ามแก้ role ตัวเอง | `user.postgres` | `/api/v1/users` (admin), `/api/v1/me` (เจ้าของ) |
| **courses** | entity `Course`, `CourseRepository` | CRUD, ติวเตอร์แก้ได้เฉพาะของตัวเอง, ลบไม่ได้ถ้ามีผู้ซื้อ → archive | `course.postgres`, `course.redis` (cache) | `/api/v1/courses` (อ่านสาธารณะ, เขียนต้องเป็น tutor) |

## 5. การเก็บข้อมูลแต่ละประเภท

| เครื่องมือ | เก็บอะไร |
|---|---|
| **PostgreSQL** | แหล่งข้อมูลจริงของทุกตารางใน DBML (users, courses, lessons, quizzes, enrollments, orders, ledger, audit_logs, ประวัติแชท ฯลฯ) |
| **Redis** | session/refresh token (มี TTL), rate limit, cache รายการคอร์ส, ตัวพัก heartbeat วิดีโอ, คิวงาน (Asynq) ถือว่า **หายได้** ระบบต้องทำงานต่อได้ |
| **S3-compatible** (MinIO/Chainguard ตอน dev → Cloudflare R2/S3 ตอน production) | วิดีโอต้นฉบับ, HLS, ไฟล์แนบ, รูปปก, ใบประกาศ ส่งให้ผู้ใช้ผ่าน signed URL; Postgres เก็บแค่ `storage_key` |
| **Centrifugo** (เฟสแชท) | ช่องทาง real-time และ presence ไม่ใช่ที่เก็บข้อมูล: บันทึกลง Postgres ก่อนแล้วค่อย publish |
| **log / metrics / error** | แยกจาก DB หลัก (Loki, Prometheus, Sentry) ส่วน `audit_logs` (เหตุการณ์ธุรกิจ) อยู่ใน Postgres |

Bucket: `video-raw`, `video-hls`, `attachments`, `public` (ชื่อใน `configs/constant.config.go`)

## 6. Authentication (login state ใน Redis)

- **Login:** ตรวจรหัสผ่านด้วย argon2id → สร้าง `sid` → เก็บ `session:{sid}` ใน Redis พร้อม TTL (user id, role, อุปกรณ์) → ส่ง **access token** (JWT อายุ ~15 นาที มี `sid`) และ **refresh token** (สุ่มแบบ opaque เก็บใน Redis)
- **ทุก request:** middleware ตรวจลายเซ็น JWT แล้วเช็กว่า `session:{sid}` ยังอยู่ ถ้าไม่อยู่ → 401 ทำให้ logout/ระงับผู้ใช้มีผลทันที
- **Refresh:** หมุน refresh token ทุกครั้ง (ใช้ได้ครั้งเดียว) ตรวจพบการใช้ซ้ำ → ล้างทั้ง session
- **Logout:** `DEL session:{sid}`
- **RBAC:** role อยู่ใน `users.role` (student / tutor / admin / finance / support) ตรวจที่ `middleware/rbac.go` และตรวจความเป็นเจ้าของที่ usecase
- รหัสผ่านเก็บเป็น hash (argon2id) เท่านั้น

## 7. ข้อตกลงในการเขียนโค้ด

- **Transaction:** usecase เรียก `TxManager.WithTx(ctx, func(ctx) error)` repository รับ `DBTX` (pool หรือ tx) จึงใช้ฟังก์ชันเดียวกันได้ทั้งในและนอก transaction
- **Cache-aside:** อ่าน cache → ไม่เจอถาม DB → เก็บกลับ; ตอนแก้ข้อมูลให้ลบ key ที่ usecase ที่เดียว; ตัวช่วยทั่วไป (`Get/SetEx/Del/JSON`) อยู่ใน `pkg/cache`
- **Error:** domain นิยาม error ของธุรกิจ (`ErrNotFound`, `ErrForbidden`, ...) delivery แปลงเป็น HTTP status
- **DTO:** request/response อยู่ที่ delivery ไม่ส่ง entity ออกไปตรง ๆ (กันรั่วฟิลด์ เช่น `password_hash`)
- **ID:** ใช้ UUIDv7 สร้างฝั่ง Go (`google/uuid` v1.6)
- **Pagination:** ทุก list endpoint
- **Config:** อ่านจาก `.env` (ไม่ commit) ค่า secret ห้ามเขียนใน `docker-compose.yml`
- **Test:** usecase ทดสอบด้วย mock ของ interface ใน domain ไม่ต้องมี DB

## 8. Tech stack (backend)

Go 1.24 · Fiber v2 · PostgreSQL 16 (`pgx/v5`, `sqlc` ภายหลังได้) · Redis 7 · S3 API (`aws-sdk-go-v2`) · migration: `goose` · Centrifugo (เฟสแชท)

## 9. ลำดับการสร้าง

1. จัดโฟลเดอร์ใหม่ + `TxManager` + adapter Postgres/Redis
2. Migration จาก DBML (เริ่มจากตาราง users, courses และที่เกี่ยวข้อง)
3. Feature `auth` → `users` → `courses`
4. เฟสต่อไป: lessons/quiz → enrollment/progress → report → chat → payment

## 10. เรื่องที่ยังรอตัดสินใจ

- TU-CRS-04 (ประเภทคอร์ส): ใช้ฟรี / เสียเงิน / เฉพาะผู้ได้รับเชิญ ไปก่อน (เป็น enum แก้ง่าย) — รอยืนยันประโยคเดิมในเอกสาร requirement
- เฟสแรกขายคอร์สจริงหรือไม่ (กระทบการเลื่อน Payment/Revenue)
- วิดีโอ: อัปโหลดเอง (HLS) อย่างเดียว หรือรองรับ YouTube ด้วย
- แยก entity ของ domain ออกจากแถว DB เมื่อไร
- MinIO ถูกถอด image จาก Docker Hub/Quay แล้ว: dev ใช้ Chainguard ชั่วคราว production ใช้ R2/S3
