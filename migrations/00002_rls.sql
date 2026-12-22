-- +goose Up
-- The server connects as santrilink_app, which has no BYPASSRLS. Each
-- request opens a transaction and sets app.pesantren_id, app.user_id and
-- app.role with set_config(..., true), so the settings end with it.

-- +goose StatementBegin
do $$
begin
    if not exists (select 1 from pg_roles where rolname = 'santrilink_app') then
        create role santrilink_app login nobypassrls;
    end if;
end
$$;
-- +goose StatementEnd

create function app_pesantren() returns uuid language sql stable as
$$ select nullif(current_setting('app.pesantren_id', true), '')::uuid $$;

create function app_user() returns uuid language sql stable as
$$ select nullif(current_setting('app.user_id', true), '')::uuid $$;

-- The demo locks its clock so screenshots never drift; production leaves
-- app.now unset and gets now().
create function app_now() returns timestamptz language sql stable as
$$ select coalesce(nullif(current_setting('app.now', true), '')::timestamptz, now()) $$;

create function app_is_wali() returns bool language sql stable as
$$ select coalesce(current_setting('app.role', true), '') = 'wali' $$;

-- A wali sees a santri only through guardian_links; staff see all of the
-- pesantren. security definer so the check itself is not filtered.
create function app_sees_santri(s uuid) returns bool language sql stable security definer
set search_path = public as
$$ select not app_is_wali() or exists (
       select 1 from guardian_links g where g.santri_id = s and g.guardian_id = app_user()) $$;

-- Login needs the pesantren before any context is set.
create function app_pesantren_by_slug(s text) returns table (id uuid, name text, timezone text)
language sql stable security definer set search_path = public as
$$ select id, name, timezone from pesantren where slug = s and archived_at is null $$;

alter table pesantren enable row level security;
create policy tenant on pesantren using (id = app_pesantren());

-- +goose StatementBegin
do $$
declare t text;
begin
    foreach t in array array[
        'users', 'rooms', 'santri', 'room_assignments', 'guardian_links',
        'santri_conditions', 'violations', 'leave_types', 'approval_rules',
        'leave_requests', 'leave_events', 'leave_approvals', 'leave_passes',
        'gates', 'gate_scans', 'duty_rosters', 'duty_assignments', 'duty_changes',
        'roll_calls', 'roll_call_marks', 'notifications', 'audit_logs'
    ] loop
        execute format('alter table %I enable row level security', t);
        execute format('alter table %I force row level security', t);
        execute format(
            'create policy tenant on %I using (pesantren_id = app_pesantren()) with check (pesantren_id = app_pesantren())', t);
    end loop;
end
$$;
-- +goose StatementEnd

-- Restrictive policies narrow what a wali sees on top of the tenant rule.
create policy wali_child on santri as restrictive using (app_sees_santri(id));
create policy wali_child on leave_requests as restrictive using (app_sees_santri(santri_id));
create policy wali_child on leave_passes as restrictive using (
    not app_is_wali() or exists (
        select 1 from leave_requests r where r.id = leave_request_id));
create policy wali_child on leave_events as restrictive using (
    not app_is_wali() or exists (
        select 1 from leave_requests r where r.id = leave_request_id));
create policy wali_child on guardian_links as restrictive using (
    not app_is_wali() or guardian_id = app_user());
create policy wali_child on room_assignments as restrictive using (app_sees_santri(santri_id));
create policy wali_child on gate_scans as restrictive using (not app_is_wali());
create policy wali_child on santri_conditions as restrictive using (not app_is_wali());
create policy wali_child on violations as restrictive using (not app_is_wali());
create policy own_inbox on notifications as restrictive using (
    not app_is_wali() or recipient_id = app_user());

grant usage on schema public to santrilink_app;
grant select, insert, update, delete on all tables in schema public to santrilink_app;
grant execute on all functions in schema public to santrilink_app;

-- Derived views run with the caller's rights, so RLS still applies.
create view on_campus_now with (security_invoker = true) as
select s.id as santri_id, s.pesantren_id,
       case
           when r.status = 'out' and r.return_due_at < app_now() then 'late'
           when r.status = 'out' then 'on_leave'
           else 'on_campus'
       end as state,
       r.id as leave_request_id, r.return_due_at
from santri s
left join lateral (
    select lr.id, lr.status, lr.return_due_at from leave_requests lr
    where lr.santri_id = s.id and lr.status = 'out'
    order by lr.depart_at desc limit 1
) r on true
where s.status = 'active' and s.archived_at is null;

create view duty_fairness with (security_invoker = true) as
select a.pesantren_id, a.santri_id, date_trunc('month', a.duty_date)::date as month,
       count(*) as duties, max(a.duty_date) as last_duty
from duty_assignments a
join duty_rosters r on r.id = a.roster_id and r.status = 'published'
where a.santri_id is not null
group by a.pesantren_id, a.santri_id, date_trunc('month', a.duty_date);

create view monthly_report with (security_invoker = true) as
select lr.pesantren_id, date_trunc('month', lr.depart_at)::date as month,
       count(*) filter (where lr.status in ('out', 'returned', 'returned_late')) as leaves_taken,
       count(*) filter (where lr.status = 'returned_late') as returned_late,
       count(*) filter (where lr.status = 'rejected') as rejected
from leave_requests lr
group by lr.pesantren_id, date_trunc('month', lr.depart_at);

grant select on on_campus_now, duty_fairness, monthly_report to santrilink_app;

-- +goose Down
drop view monthly_report, duty_fairness, on_campus_now;
drop function app_pesantren_by_slug, app_sees_santri, app_is_wali, app_now, app_user, app_pesantren cascade;
