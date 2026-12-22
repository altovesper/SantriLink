-- +goose Up
-- Schema from docs/ERD.md. Every table owned by a pesantren carries
-- pesantren_id and is protected by row-level security (00002).

create type gender_type as enum ('putra', 'putri', 'campur');
create type user_role as enum ('pengasuh', 'pengurus', 'musyrif', 'petugas_gerbang', 'wali');
create type active_status as enum ('active', 'inactive');
create type gender as enum ('l', 'p');
create type santri_status as enum ('active', 'graduated', 'left');
create type guardian_relation as enum ('ayah', 'ibu', 'wali');
create type condition_kind as enum ('sick', 'exempt', 'sanction');
create type leave_status as enum ('submitted', 'in_review', 'approved', 'rejected', 'cancelled', 'out', 'returned', 'returned_late', 'expired');
create type approval_decision as enum ('approved', 'rejected', 'auto_approved');
create type scan_direction as enum ('out', 'in');
create type roster_status as enum ('draft', 'published', 'archived');
create type assignment_status as enum ('planned', 'done', 'missed', 'gap');
create type duty_change_kind as enum ('swap', 'borrow_from_room', 'manual');
create type roll_call_kind as enum ('nightly', 'emergency');
create type mark_kind as enum ('present', 'on_leave', 'sick', 'missing');
create type notification_channel as enum ('in_app', 'whatsapp_preview');

create table pesantren (
    id uuid primary key default uuidv7(),
    slug text not null unique,
    name text not null,
    gender_type gender_type not null,
    timezone text not null default 'Asia/Jakarta',
    settings jsonb not null default '{}',
    -- Ed25519 public keys for leave passes; the private key never lives here.
    pass_public_keys text[] not null default '{}',
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    archived_at timestamptz
);

create table users (
    id uuid primary key default uuidv7(),
    pesantren_id uuid not null references pesantren,
    name text not null,
    phone text,
    login text not null,
    role user_role not null,
    status active_status not null default 'active',
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    archived_at timestamptz,
    unique (pesantren_id, login)
);

create table rooms (
    id uuid primary key default uuidv7(),
    pesantren_id uuid not null references pesantren,
    name text not null,
    building text not null default '',
    capacity int not null check (capacity > 0),
    musyrif_id uuid references users,
    sort_order int not null default 0,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    archived_at timestamptz,
    unique (pesantren_id, name)
);

create table santri (
    id uuid primary key default uuidv7(),
    pesantren_id uuid not null references pesantren,
    nis text not null,
    name text not null,
    name_arabic text,
    gender gender not null,
    birth_date date not null,
    class_level text not null,
    photo_url text,
    status santri_status not null default 'active',
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    archived_at timestamptz,
    unique (pesantren_id, nis)
);

create table room_assignments (
    id uuid primary key default uuidv7(),
    pesantren_id uuid not null references pesantren,
    santri_id uuid not null references santri,
    room_id uuid not null references rooms,
    from_date date not null,
    to_date date,
    created_at timestamptz not null default now(),
    check (to_date is null or to_date >= from_date)
);
create index on room_assignments (room_id, from_date);

create table guardian_links (
    pesantren_id uuid not null references pesantren,
    santri_id uuid not null references santri,
    guardian_id uuid not null references users,
    relation guardian_relation not null,
    is_primary bool not null default false,
    created_at timestamptz not null default now(),
    primary key (santri_id, guardian_id)
);

create table santri_conditions (
    id uuid primary key default uuidv7(),
    pesantren_id uuid not null references pesantren,
    santri_id uuid not null references santri,
    kind condition_kind not null,
    from_date date not null,
    to_date date not null,
    note text not null default '',
    recorded_by uuid references users,
    created_at timestamptz not null default now(),
    check (to_date >= from_date)
);

create table violations (
    id uuid primary key default uuidv7(),
    pesantren_id uuid not null references pesantren,
    santri_id uuid not null references santri,
    category text not null,
    points int not null,
    note text not null default '',
    recorded_by uuid references users,
    at timestamptz not null,
    created_at timestamptz not null default now()
);

create table leave_types (
    id uuid primary key default uuidv7(),
    pesantren_id uuid not null references pesantren,
    code text not null,
    name text not null,
    default_max_hours int not null check (default_max_hours > 0),
    approval_levels int not null check (approval_levels in (1, 2)),
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    unique (pesantren_id, code)
);

create table approval_rules (
    id uuid primary key default uuidv7(),
    pesantren_id uuid not null references pesantren,
    leave_type_id uuid not null references leave_types,
    auto_approve_max_hours int not null default 0,
    max_per_month int,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);

create table leave_requests (
    id uuid primary key default uuidv7(),
    pesantren_id uuid not null references pesantren,
    santri_id uuid not null references santri,
    leave_type_id uuid not null references leave_types,
    submitted_by uuid not null references users,
    depart_at timestamptz not null,
    return_due_at timestamptz not null,
    destination text not null,
    reason text not null,
    pickup_person text not null default '',
    status leave_status not null,
    approvals int not null default 0,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    check (return_due_at > depart_at)
);
create index on leave_requests (pesantren_id, status);

-- Every status change, with who, when, from, to and why.
create table leave_events (
    id uuid primary key default uuidv7(),
    pesantren_id uuid not null references pesantren,
    leave_request_id uuid not null references leave_requests,
    actor_id uuid references users,
    from_status leave_status,
    to_status leave_status not null,
    note text not null default '',
    at timestamptz not null default now()
);
create index on leave_events (leave_request_id, at);

create table leave_approvals (
    id uuid primary key default uuidv7(),
    pesantren_id uuid not null references pesantren,
    leave_request_id uuid not null references leave_requests,
    approver_id uuid references users,
    level int not null check (level in (1, 2)),
    decision approval_decision not null,
    note text not null default '',
    at timestamptz not null default now()
);

create table leave_passes (
    id uuid primary key default uuidv7(),
    pesantren_id uuid not null references pesantren,
    leave_request_id uuid not null unique references leave_requests,
    token text not null,
    valid_from timestamptz not null,
    valid_until timestamptz not null,
    revoked_at timestamptz,
    created_at timestamptz not null default now()
);

create table gates (
    id uuid primary key default uuidv7(),
    pesantren_id uuid not null references pesantren,
    name text not null,
    created_at timestamptz not null default now()
);

create table gate_scans (
    -- Made on the phone with UUID v7, so an offline scan sent twice is the
    -- same row.
    id uuid primary key,
    pesantren_id uuid not null references pesantren,
    leave_pass_id uuid not null references leave_passes,
    gate_id uuid not null references gates,
    scanned_by uuid references users,
    direction scan_direction not null,
    scanned_at timestamptz not null,
    late_minutes int not null default 0,
    captured_offline bool not null default false,
    created_at timestamptz not null default now(),
    unique (leave_pass_id, direction)
);

create table duty_rosters (
    id uuid primary key default uuidv7(),
    pesantren_id uuid not null references pesantren,
    period_start date not null,
    period_end date not null,
    status roster_status not null default 'draft',
    engine_version text not null,
    generated_by uuid references users,
    published_at timestamptz,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    check (period_end >= period_start)
);

create table duty_assignments (
    id uuid primary key default uuidv7(),
    pesantren_id uuid not null references pesantren,
    roster_id uuid not null references duty_rosters on delete cascade,
    duty_date date not null,
    room_id uuid not null references rooms,
    santri_id uuid references santri,
    status assignment_status not null,
    reason_code text not null,
    reason_facts jsonb not null,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    unique (roster_id, duty_date, room_id),
    check ((santri_id is null) = (status = 'gap'))
);
create index on duty_assignments (santri_id, duty_date);

create table duty_changes (
    id uuid primary key default uuidv7(),
    pesantren_id uuid not null references pesantren,
    assignment_id uuid not null references duty_assignments on delete cascade,
    kind duty_change_kind not null,
    from_santri_id uuid references santri,
    to_santri_id uuid references santri,
    changed_by uuid references users,
    reason text not null,
    at timestamptz not null default now()
);

create table roll_calls (
    id uuid primary key default uuidv7(),
    pesantren_id uuid not null references pesantren,
    held_at timestamptz not null,
    kind roll_call_kind not null,
    led_by uuid references users,
    created_at timestamptz not null default now()
);

create table roll_call_marks (
    pesantren_id uuid not null references pesantren,
    roll_call_id uuid not null references roll_calls on delete cascade,
    santri_id uuid not null references santri,
    mark mark_kind not null,
    primary key (roll_call_id, santri_id)
);

create table notifications (
    id uuid primary key default uuidv7(),
    pesantren_id uuid not null references pesantren,
    recipient_id uuid not null references users,
    template text not null,
    payload jsonb not null,
    channel notification_channel not null,
    sent_at timestamptz not null default now(),
    read_at timestamptz
);
create index on notifications (recipient_id, sent_at desc);

create table audit_logs (
    id uuid primary key default uuidv7(),
    pesantren_id uuid not null references pesantren,
    actor_id uuid references users,
    action text not null,
    entity text not null,
    entity_id uuid,
    diff jsonb not null default '{}',
    at timestamptz not null default now()
);

-- +goose Down
drop table audit_logs, notifications, roll_call_marks, roll_calls, duty_changes,
    duty_assignments, duty_rosters, gate_scans, gates, leave_passes, leave_approvals,
    leave_events, leave_requests, approval_rules, leave_types, violations,
    santri_conditions, guardian_links, room_assignments, santri, rooms, users, pesantren;
drop type notification_channel, mark_kind, roll_call_kind, duty_change_kind,
    assignment_status, roster_status, scan_direction, approval_decision, leave_status,
    condition_kind, guardian_relation, santri_status, gender, active_status, user_role, gender_type;
