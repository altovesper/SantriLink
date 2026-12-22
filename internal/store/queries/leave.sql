-- name: LeaveTypes :many
select t.*, coalesce(ar.auto_approve_max_hours, 0) as auto_approve_max_hours
from leave_types t left join approval_rules ar on ar.leave_type_id = t.id
order by t.default_max_hours desc;

-- name: LeaveType :one
select t.*, coalesce(ar.auto_approve_max_hours, 0) as auto_approve_max_hours
from leave_types t left join approval_rules ar on ar.leave_type_id = t.id where t.id = @id;

-- name: CountLeaves :one
select count(*) from leave_requests lr
where (coalesce(cardinality(@statuses::text[]), 0) = 0 or lr.status::text = any(@statuses::text[]));

-- name: ListLeaves :many
select lr.*, s.name as santri_name, s.nis, r.name as room_name, t.name as type_name,
       t.approval_levels, u.name as submitted_by_name
from leave_requests lr
join santri s on s.id = lr.santri_id
join room_assignments ra on ra.santri_id = s.id and ra.to_date is null
join rooms r on r.id = ra.room_id
join leave_types t on t.id = lr.leave_type_id
join users u on u.id = lr.submitted_by
where (coalesce(cardinality(@statuses::text[]), 0) = 0 or lr.status::text = any(@statuses::text[]))
order by
  case when lr.status = 'out' and lr.return_due_at < app_now() then 0
       when lr.status in ('submitted', 'in_review') then 1 else 2 end,
  case when lr.status in ('submitted', 'in_review', 'approved') then lr.depart_at end asc,
  lr.updated_at desc
limit @lim offset @off;

-- name: Leave :one
select lr.*, s.name as santri_name, s.nis, r.name as room_name, r.musyrif_id,
       t.name as type_name, t.approval_levels, u.name as submitted_by_name
from leave_requests lr
join santri s on s.id = lr.santri_id
join room_assignments ra on ra.santri_id = s.id and ra.to_date is null
join rooms r on r.id = ra.room_id
join leave_types t on t.id = lr.leave_type_id
join users u on u.id = lr.submitted_by
where lr.id = @id;

-- name: LeaveForUpdate :one
select * from leave_requests where id = @id for update;

-- name: ChildLeaves :many
select lr.*, t.name as type_name, t.approval_levels
from leave_requests lr join leave_types t on t.id = lr.leave_type_id
where lr.santri_id = @santri_id
order by lr.depart_at desc limit @lim;

-- name: InsertLeave :one
insert into leave_requests (pesantren_id, santri_id, leave_type_id, submitted_by, depart_at, return_due_at,
                            destination, reason, pickup_person, status, created_at, updated_at)
values (app_pesantren(), @santri_id, @leave_type_id, app_user(), @depart_at, @return_due_at,
        @destination, @reason, @pickup_person, @status, @created_at, @created_at)
returning *;

-- name: UpdateLeave :exec
update leave_requests set status = @status, approvals = @approvals, updated_at = @at where id = @id;

-- name: InsertLeaveEvent :exec
insert into leave_events (pesantren_id, leave_request_id, actor_id, from_status, to_status, note, at)
values (app_pesantren(), @leave_request_id, app_user(), @from_status, @to_status, @note, @at);

-- name: LeaveEvents :many
select e.*, coalesce(u.name, 'Sistem') as actor_name, coalesce(u.role::text, '') as actor_role
from leave_events e left join users u on u.id = e.actor_id
where e.leave_request_id = @leave_request_id order by e.at;

-- name: InsertApproval :exec
insert into leave_approvals (pesantren_id, leave_request_id, approver_id, level, decision, note, at)
values (app_pesantren(), @leave_request_id, app_user(), @level, @decision, @note, @at);

-- name: InsertPassWithID :one
-- The id is made before signing, because the token carries it.
insert into leave_passes (id, pesantren_id, leave_request_id, token, valid_from, valid_until)
values (@id, app_pesantren(), @leave_request_id, @token, @valid_from, @valid_until)
returning *;

-- name: PassForLeave :one
select * from leave_passes where leave_request_id = @leave_request_id;

-- name: PassByID :one
select p.*, lr.santri_id, lr.status, lr.return_due_at, s.name as santri_name, s.nis, r.name as room_name
from leave_passes p join leave_requests lr on lr.id = p.leave_request_id
join santri s on s.id = lr.santri_id
join room_assignments ra on ra.santri_id = s.id and ra.to_date is null
join rooms r on r.id = ra.room_id
where p.id = @id;

-- name: RevokedPasses :many
select id from leave_passes where revoked_at is not null;

-- name: RevokePass :exec
update leave_passes set revoked_at = @at where leave_request_id = @leave_request_id and revoked_at is null;

-- name: Gates :many
select * from gates order by name;

-- name: InsertScan :execrows
insert into gate_scans (id, pesantren_id, leave_pass_id, gate_id, scanned_by, direction, scanned_at, late_minutes, captured_offline)
values (@id, app_pesantren(), @leave_pass_id, @gate_id, app_user(), @direction, @scanned_at, @late_minutes, @captured_offline)
on conflict (leave_pass_id, direction) do nothing;

-- name: ScanFor :one
select * from gate_scans where leave_pass_id = @leave_pass_id and direction = @direction;

-- name: RecentScans :many
select g.*, s.name as santri_name, r.name as room_name
from gate_scans g join leave_passes p on p.id = g.leave_pass_id
join leave_requests lr on lr.id = p.leave_request_id
join santri s on s.id = lr.santri_id
join room_assignments ra on ra.santri_id = s.id and ra.to_date is null
join rooms r on r.id = ra.room_id
order by g.scanned_at desc limit @lim;

-- name: InsertNotification :exec
insert into notifications (pesantren_id, recipient_id, template, payload, channel, sent_at)
values (app_pesantren(), @recipient_id, @template, @payload, @channel, @sent_at);

-- name: Notifications :many
select * from notifications where recipient_id = @recipient_id order by sent_at desc limit @lim;

-- name: MonthlyLeaveStats :one
select count(*) filter (where status in ('out', 'returned', 'returned_late'))::int as taken,
       count(*) filter (where status = 'returned_late')::int as late,
       count(*) filter (where status = 'rejected')::int as rejected,
       count(*) filter (where status in ('submitted', 'in_review'))::int as waiting
from leave_requests where depart_at >= @since and depart_at < @until;

-- name: LateReturnsBySantri :many
select s.id, s.name, r.name as room_name, count(*)::int as times, sum(g.late_minutes)::int as minutes
from gate_scans g join leave_passes p on p.id = g.leave_pass_id
join leave_requests lr on lr.id = p.leave_request_id
join santri s on s.id = lr.santri_id
join room_assignments ra on ra.santri_id = s.id and ra.to_date is null
join rooms r on r.id = ra.room_id
where g.direction = 'in' and g.late_minutes > 0 and g.scanned_at >= @since and g.scanned_at < @until
group by s.id, s.name, r.name order by minutes desc;

-- name: InsertSystemLeaveEvent :exec
-- Events no person triggered, such as an approval by rule.
insert into leave_events (pesantren_id, leave_request_id, actor_id, from_status, to_status, note, at)
values (app_pesantren(), @leave_request_id, null, @from_status, @to_status, @note, @at);

-- name: InsertAutoApproval :exec
insert into leave_approvals (pesantren_id, leave_request_id, approver_id, level, decision, note, at)
values (app_pesantren(), @leave_request_id, null, 1, 'auto_approved', 'Aturan otomatis', @at);

-- name: ScanByID :one
select g.*, lr.status as leave_status
from gate_scans g join leave_passes p on p.id = g.leave_pass_id
join leave_requests lr on lr.id = p.leave_request_id
where g.id = @id;

-- name: ActivePasses :many
-- What the gate phone needs to work without signal.
select p.id, p.token, lr.status, lr.return_due_at, s.name as santri_name, s.nis, r.name as room_name
from leave_passes p join leave_requests lr on lr.id = p.leave_request_id
join santri s on s.id = lr.santri_id
join room_assignments ra on ra.santri_id = s.id and ra.to_date is null
join rooms r on r.id = ra.room_id
where p.revoked_at is null and lr.status in ('approved', 'out')
order by lr.return_due_at;

-- name: NotificationsPage :many
select * from notifications where recipient_id = @recipient_id order by sent_at desc limit @lim offset @off;

-- name: CountNotifications :one
select count(*) from notifications where recipient_id = @recipient_id;
