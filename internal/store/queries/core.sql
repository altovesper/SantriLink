-- name: Pesantren :one
select id, slug, name, timezone, pass_public_keys, settings from pesantren where id = app_pesantren();

-- name: UserByLogin :one
select * from users where login = @login and status = 'active' and archived_at is null;

-- name: User :one
select * from users where id = @id;

-- name: ListStaff :many
select * from users where role <> 'wali' and archived_at is null order by role, name;

-- name: ListRooms :many
select r.*, coalesce(m.name, '') as musyrif_name,
       (select count(*) from room_assignments ra
         where ra.room_id = r.id and ra.from_date <= @day::date
           and (ra.to_date is null or ra.to_date >= @day::date)) as residents
from rooms r left join users m on m.id = r.musyrif_id
where r.archived_at is null
order by r.sort_order, r.name;

-- name: ListResidents :many
-- Residents of every room on a date.
select s.id, s.name, s.nis, s.class_level, ra.room_id
from room_assignments ra join santri s on s.id = ra.santri_id
where ra.from_date <= @day::date and (ra.to_date is null or ra.to_date >= @day::date)
  and s.status = 'active' and s.archived_at is null
order by ra.room_id, s.name;

-- name: CountSantri :one
select count(*) from santri s
join room_assignments ra on ra.santri_id = s.id and ra.to_date is null
where s.status = 'active' and s.archived_at is null
  and (@room::uuid = '00000000-0000-0000-0000-000000000000' or ra.room_id = @room)
  and (@q::text = '' or s.name ilike '%' || @q || '%' or s.nis ilike @q || '%');

-- name: ListSantri :many
select s.id, s.nis, s.name, s.name_arabic, s.class_level, r.id as room_id, r.name as room_name,
       coalesce(o.state, 'on_campus') as state,
       coalesce(g.name, '') as guardian_name
from santri s
join room_assignments ra on ra.santri_id = s.id and ra.to_date is null
join rooms r on r.id = ra.room_id
left join on_campus_now o on o.santri_id = s.id
left join lateral (
    select u.name from guardian_links gl join users u on u.id = gl.guardian_id
    where gl.santri_id = s.id order by gl.is_primary desc limit 1
) g on true
where s.status = 'active' and s.archived_at is null
  and (@room::uuid = '00000000-0000-0000-0000-000000000000' or ra.room_id = @room)
  and (@q::text = '' or s.name ilike '%' || @q || '%' or s.nis ilike @q || '%')
order by r.sort_order, s.name
limit @lim offset @off;

-- name: Santri :one
select s.*, r.id as room_id, r.name as room_name, coalesce(o.state, 'on_campus') as state
from santri s
join room_assignments ra on ra.santri_id = s.id and ra.to_date is null
join rooms r on r.id = ra.room_id
left join on_campus_now o on o.santri_id = s.id
where s.id = @id;

-- name: Guardians :many
select u.id, u.name, gl.relation, gl.is_primary
from guardian_links gl join users u on u.id = gl.guardian_id
where gl.santri_id = @santri_id order by gl.is_primary desc;

-- name: Children :many
-- For a wali, RLS already narrows this to their own children.
select s.id, s.name, s.nis, s.class_level, r.name as room_name,
       coalesce(o.state, 'on_campus') as state, gl.relation,
       coalesce(m.name, '')::text as musyrif_name
from santri s
join guardian_links gl on gl.santri_id = s.id and gl.guardian_id = app_user()
join room_assignments ra on ra.santri_id = s.id and ra.to_date is null
join rooms r on r.id = ra.room_id
left join users m on m.id = r.musyrif_id
left join on_campus_now o on o.santri_id = s.id
order by s.name;

-- name: CampusCounts :many
select o.state::text as state, count(*) as n from on_campus_now o group by o.state;

-- name: ListConditions :many
select c.*, s.name as santri_name from santri_conditions c join santri s on s.id = c.santri_id
where c.from_date <= @until::date and c.to_date >= @since::date
order by c.from_date;

-- name: InsertAudit :exec
insert into audit_logs (pesantren_id, actor_id, action, entity, entity_id, diff)
values (app_pesantren(), app_user(), @action, @entity, @entity_id, @diff);
