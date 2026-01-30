SELECT m.id, m.name, p.status AS pendidikan_terakhir, m.time_create FROM murid m JOIN pendidikan p On p.id_murid = m.id
join (
select id_murid, MAX(time_create) as last_time from pendidikan group by id_murid
) l on l.id_murid = p.id_murid and l.last_time = p.time_create 
