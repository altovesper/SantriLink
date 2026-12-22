-- name: DutyHistory :many
-- Published nights before a date, the engine's memory.
select a.santri_id::uuid as santri_id, a.duty_date
from duty_assignments a join duty_rosters r on r.id = a.roster_id
where r.status = 'published' and a.santri_id is not null
  and a.duty_date < @before::date and a.duty_date >= @since::date;

-- name: LeaveAbsences :many
-- Leaves that keep a santri away on some night in the period.
select lr.santri_id, lr.depart_at, lr.return_due_at
from leave_requests lr
where lr.status in ('approved', 'out', 'in_review', 'submitted')
  and lr.depart_at::date <= @until::date and lr.return_due_at::date >= @since::date;

-- name: CreateRoster :one
insert into duty_rosters (pesantren_id, period_start, period_end, status, engine_version, generated_by)
values (app_pesantren(), @period_start, @period_end, 'draft', @engine_version, app_user())
returning *;

-- name: DeleteDrafts :exec
delete from duty_rosters where status = 'draft';

-- name: InsertAssignments :copyfrom
insert into duty_assignments (pesantren_id, roster_id, duty_date, room_id, santri_id, status, reason_code, reason_facts)
values (@pesantren_id, @roster_id, @duty_date, @room_id, @santri_id, @status, @reason_code, @reason_facts);

-- name: Roster :one
select * from duty_rosters where id = @id;

-- name: CurrentRoster :one
-- The draft being edited if there is one, otherwise the newest published.
select * from duty_rosters where status in ('draft', 'published')
order by (status = 'draft') desc, period_start desc limit 1;

-- name: PublishedRosterOn :one
select * from duty_rosters where status = 'published'
  and period_start <= @day::date and period_end >= @day::date
order by published_at desc limit 1;

-- name: RosterAssignments :many
select a.*, coalesce(s.name, '') as santri_name, r.name as room_name
from duty_assignments a
join rooms r on r.id = a.room_id
left join santri s on s.id = a.santri_id
where a.roster_id = @roster_id
order by a.duty_date, r.sort_order;

-- name: Assignment :one
select a.*, coalesce(s.name, '') as santri_name, r.name as room_name
from duty_assignments a join rooms r on r.id = a.room_id left join santri s on s.id = a.santri_id
where a.id = @id;

-- name: TonightDuty :many
select a.id, a.room_id, r.name as room_name, a.santri_id, coalesce(s.name, '') as santri_name,
       a.status, a.reason_code, a.reason_facts
from duty_assignments a
join duty_rosters ro on ro.id = a.roster_id and ro.status = 'published'
join rooms r on r.id = a.room_id
left join santri s on s.id = a.santri_id
where a.duty_date = @day::date
order by r.sort_order;

-- name: SetAssignmentSantri :exec
update duty_assignments
set santri_id = @santri_id, status = @status, reason_code = @reason_code, updated_at = now()
where id = @id;

-- name: InsertDutyChange :exec
insert into duty_changes (pesantren_id, assignment_id, kind, from_santri_id, to_santri_id, changed_by, reason)
values (app_pesantren(), @assignment_id, @kind, @from_santri_id, @to_santri_id, app_user(), @reason);

-- name: RosterChanges :many
select c.*, coalesce(u.name, '') as changed_by_name, a.duty_date, r.name as room_name
from duty_changes c join duty_assignments a on a.id = c.assignment_id
join rooms r on r.id = a.room_id left join users u on u.id = c.changed_by
where a.roster_id = @roster_id order by c.at desc;

-- name: ArchivePublishedOverlapping :exec
update duty_rosters set status = 'archived', updated_at = now()
where status = 'published' and period_start <= @period_end::date and period_end >= @period_start::date;

-- name: PublishRoster :exec
update duty_rosters set status = 'published', published_at = now(), updated_at = now() where id = @id;

-- name: Fairness :many
select f.santri_id, s.name, r.id as room_id, r.name as room_name, sum(f.duties)::int as duties
from duty_fairness f join santri s on s.id = f.santri_id
join room_assignments ra on ra.santri_id = s.id and ra.to_date is null
join rooms r on r.id = ra.room_id
where f.month >= @since::date
group by f.santri_id, s.name, r.id, r.name, r.sort_order
order by r.sort_order, s.name;

-- name: ListRosters :many
select * from duty_rosters where status in ('draft', 'published') and period_end >= @day::date
order by period_start;

-- name: AssignmentChanges :many
select c.*, coalesce(u.name, '') as changed_by_name,
       coalesce(f.name, '') as from_name, coalesce(t.name, '') as to_name
from duty_changes c left join users u on u.id = c.changed_by
left join santri f on f.id = c.from_santri_id left join santri t on t.id = c.to_santri_id
where c.assignment_id = @assignment_id order by c.at desc;

-- name: CountRosterChanges :one
select count(*) from duty_changes c join duty_assignments a on a.id = c.assignment_id
where a.roster_id = @roster_id;
