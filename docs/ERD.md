# SantriLink: model data (ERD)

Postgres 19 (juga jalan di 18). Diterjemahkan ke migrasi SQL goose di `migrations/` dan kode Go lewat sqlc (lihat bagian 5). Konvensi: kunci UUID v7, buku besar tambah-saja (saldo selalu turunan), status lewat enum dan tabel event, Row-Level Security per organisasi. Multi-pesantren (`pesantren_id`). Santri tidak punya akun; mereka entitas data, bukan pengguna.

## 1. Diagram

```mermaid
erDiagram
    pesantren ||--o{ users : has
    pesantren ||--o{ rooms : has
    pesantren ||--o{ santri : enrolls
    pesantren ||--o{ gates : has
    pesantren ||--o{ leave_types : defines
    pesantren ||--o{ approval_rules : defines

    rooms ||--o{ room_assignments : houses
    santri ||--o{ room_assignments : lives_in
    users |o--o{ rooms : "musyrif of"

    santri ||--o{ guardian_links : has
    users ||--o{ guardian_links : "is guardian"

    santri ||--o{ santri_conditions : has
    santri ||--o{ violations : records

    santri ||--o{ leave_requests : for
    leave_types ||--o{ leave_requests : typed
    users ||--o{ leave_requests : submits
    leave_requests ||--o{ leave_approvals : reviewed_in
    leave_requests ||--o{ leave_events : logs
    leave_requests ||--o| leave_passes : issues
    leave_passes ||--o{ gate_scans : scanned
    gates ||--o{ gate_scans : at

    pesantren ||--o{ duty_rosters : plans
    duty_rosters ||--|{ duty_assignments : contains
    rooms ||--o{ duty_assignments : for
    santri |o--o{ duty_assignments : assigned
    duty_assignments ||--o{ duty_changes : changed_by

    pesantren ||--o{ roll_calls : holds
    roll_calls ||--|{ roll_call_marks : contains
    santri ||--o{ roll_call_marks : marked

    users ||--o{ notifications : receives
    pesantren ||--o{ audit_logs : records

    pesantren {
        uuid id PK
        text name
        enum gender_type "putra, putri, campur"
        text timezone
        jsonb settings "jam malam, jam piket, jumlah kamar"
    }
    users {
        uuid id PK
        uuid pesantren_id FK
        text name
        text phone
        enum role "pengasuh, pengurus, musyrif, petugas_gerbang, wali"
        enum status "active, inactive"
    }
    rooms {
        uuid id PK
        uuid pesantren_id FK
        text name "Kamar Al-Fatih"
        text building
        int capacity
        uuid musyrif_id FK
    }
    santri {
        uuid id PK
        uuid pesantren_id FK
        text nis UK
        text name
        text name_arabic
        enum gender
        date birth_date
        text class_level "1 Tsanawiyah"
        text photo_url
        enum status "active, graduated, left"
    }
    room_assignments {
        uuid id PK
        uuid santri_id FK
        uuid room_id FK
        date from_date
        date to_date "null = sekarang"
    }
    guardian_links {
        uuid santri_id FK
        uuid guardian_id FK
        enum relation "ayah, ibu, wali"
        bool is_primary
    }
    santri_conditions {
        uuid id PK
        uuid santri_id FK
        enum kind "sick, exempt, sanction"
        date from_date
        date to_date
        text note
        uuid recorded_by FK
    }
    violations {
        uuid id PK
        uuid santri_id FK
        text category
        int points
        text note
        uuid recorded_by FK
        timestamptz at
    }
    leave_types {
        uuid id PK
        uuid pesantren_id FK
        text name "Pulang, Berobat"
        int default_max_hours
        int approval_levels "1 atau 2"
    }
    approval_rules {
        uuid id PK
        uuid pesantren_id FK
        uuid leave_type_id FK
        int auto_approve_max_hours
        int max_per_month
    }
    leave_requests {
        uuid id PK
        uuid santri_id FK
        uuid leave_type_id FK
        uuid submitted_by FK
        timestamptz depart_at
        timestamptz return_due_at
        text destination
        text reason
        text pickup_person
        enum status "submitted, in_review, approved, rejected, cancelled, out, returned, returned_late, expired"
        timestamptz created_at
    }
    leave_approvals {
        uuid id PK
        uuid leave_request_id FK
        uuid approver_id FK
        int level
        enum decision "approved, rejected, auto_approved"
        text note
        timestamptz at
    }
    leave_events {
        uuid id PK
        uuid pesantren_id FK
        uuid leave_request_id FK
        uuid actor_id FK
        enum from_status
        enum to_status
        text note
        timestamptz at
    }
    leave_passes {
        uuid id PK
        uuid leave_request_id UK
        text token "ditandatangani Ed25519, berisi id dan masa berlaku"
        timestamptz valid_from
        timestamptz valid_until
        timestamptz revoked_at
    }
    gates {
        uuid id PK
        uuid pesantren_id FK
        text name "Gerbang utama"
    }
    gate_scans {
        uuid id PK
        uuid leave_pass_id FK
        uuid gate_id FK
        uuid scanned_by FK
        enum direction "out, in"
        timestamptz scanned_at
        int late_minutes
        bool captured_offline
    }
    duty_rosters {
        uuid id PK
        uuid pesantren_id FK
        date period_start
        date period_end
        enum status "draft, published, archived"
        text engine_version
        uuid generated_by FK
        timestamptz published_at
    }
    duty_assignments {
        uuid id PK
        uuid roster_id FK
        date duty_date
        uuid room_id FK
        uuid santri_id FK "null = celah"
        enum status "planned, done, missed, gap"
        text reason_code "fewest_duties, longest_since_last, id_tiebreak"
        jsonb reason_facts "jumlah piket, hari sejak piket terakhir, kandidat dikecualikan"
    }
    duty_changes {
        uuid id PK
        uuid assignment_id FK
        enum kind "swap, borrow_from_room, manual"
        uuid from_santri_id FK
        uuid to_santri_id FK
        uuid changed_by FK
        text reason
        timestamptz at
    }
    roll_calls {
        uuid id PK
        uuid pesantren_id FK
        timestamptz held_at
        enum kind "nightly, emergency"
        uuid led_by FK
    }
    roll_call_marks {
        uuid roll_call_id FK
        uuid santri_id FK
        enum mark "mark_kind: present, on_leave, sick, missing"
    }
    notifications {
        uuid id PK
        uuid recipient_id FK
        text template "leave_approved, santri_out, santri_late"
        jsonb payload
        enum channel "in_app, whatsapp_preview"
        timestamptz sent_at
        timestamptz read_at
    }
    audit_logs {
        uuid id PK
        uuid pesantren_id FK
        uuid actor_id FK
        text action
        text entity
        uuid entity_id
        jsonb diff
        timestamptz at
    }
```

## 2. Mesin status izin

```mermaid
stateDiagram-v2
    [*] --> submitted
    submitted --> approved: aturan otomatis
    submitted --> in_review
    in_review --> in_review: level 1 setuju, menunggu level 2
    in_review --> approved
    in_review --> rejected
    submitted --> cancelled
    approved --> out: pindai keluar
    approved --> expired: tidak dipakai sampai batas
    out --> returned: pindai masuk tepat waktu
    out --> returned_late: pindai masuk terlambat
```

## 3. Aturan integritas

| Aturan | Cara dijaga |
|---|---|
| Penghuni kamar per tanggal | `room_assignments` dengan rentang tanggal; kandidat piket diambil dari rentang yang mencakup `duty_date` |
| Satu petugas per kamar per malam | Unik (`roster_id`, `duty_date`, `room_id`) |
| Tidak piket dua malam berturut-turut | Dijaga mesin (fungsi murni) dan diuji properti; diperiksa ulang saat tukar manual |
| Alasan selalu ada | `reason_code` dan `reason_facts` wajib untuk setiap penugasan; layar membentuk kalimat dari fakta, bukan teks bebas |
| QR tidak bisa dipalsukan | Token ditandatangani kunci pesantren; aplikasi gerbang memverifikasi luring dengan kunci publik |
| Satu kali keluar, satu kali masuk | Unik (`leave_pass_id`, `direction`) |
| Wali hanya melihat anaknya | RLS: baris `santri` terlihat bagi wali hanya lewat `guardian_links` |
| Isolasi pesantren | RLS pada `pesantren_id` |

## 4. Tampilan turunan

- `on_campus_now`: santri di pondok, sedang izin, terlambat kembali.
- `duty_fairness(santri_id, month, count, days_since_last)` dan per kamar, untuk grafik keadilan.
- `monthly_report`: rekap izin, keterlambatan, jumlah piket.

## 5. Pemetaan ke Go (sqlc + pgx)

Diperbarui 22 Des 2026 untuk tumpukan Go. Diagram di atas tetap sumber; migrasi dan kode Go adalah terjemahannya.

| Di ERD | Di Postgres | Di Go (sqlc + pgx v5) |
|---|---|---|
| Nama tabel jamak `snake_case` | Sama | Struct tunggal `PascalCase` (`leave_requests` → `LeaveRequest`); sqlc menunggalkan nama otomatis |
| `uuid id PK` (UUID v7) | `id uuid primary key default uuidv7()` | `uuid.UUID` (google/uuid) lewat override sqlc; id yang dibuat di perangkat (pindai luring) memakai `uuid.NewV7()` |
| `enum` | `create type ... as enum` | Tipe string Go dengan konstanta (`LeaveStatusApproved`) dibangkitkan sqlc; mesin status di `internal/leave` memakai tipe itu |
| `timestamptz`, `date` | Sama | `time.Time`; kolom boleh-null (`to_date`, `revoked_at`) menjadi `pgtype.Timestamptz` / `pgtype.Date` |
| `jsonb` (`reason_facts`, `settings`, `diff`) | Sama | Override sqlc ke struct Go bertipe (mis. `duty.ReasonFacts`) agar alasan piket tidak berupa peta bebas |
| Tampilan turunan (`on_campus_now`, `duty_fairness`) | `create view` | sqlc membangkitkan struct baris yang sama seperti tabel |
| RLS per `pesantren_id` | `enable row level security` + kebijakan yang membaca `current_setting('app.pesantren_id')` | Setiap permintaan membuka transaksi, memanggil `set_config('app.pesantren_id', ..., true)` dan `app.user_id`, lalu menjalankan kueri sqlc di dalamnya. Aplikasi tersambung sebagai peran tanpa `BYPASSRLS` |

- Kueri ditulis tangan di `internal/store/queries/*.sql` dan dibangkitkan ke `internal/store/sqlc/`. Tidak ada ORM; setiap kueri terlihat sebagai SQL.
- Aturan integritas di bagian 3 dijaga di dua tempat: batasan unik dan kebijakan di Postgres, serta mesin murni di Go (`internal/duty`, `internal/leave`). Uji integrasi menjalankan keduanya pada Postgres sungguhan.
- Token `leave_passes.token` dibuat dan diverifikasi oleh paket `internal/pass` (Ed25519); kunci privat tidak disimpan di basis data maupun di repo.
