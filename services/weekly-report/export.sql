WITH bounds AS (
 SELECT :'week'::date AS start_day, :'week'::date + 7 AS end_day
), history AS (
 SELECT h.* FROM weekly_task_history h,bounds b
 WHERE changed_at < (end_day::timestamp AT TIME ZONE 'America/La_Paz')
), latest AS (
 SELECT DISTINCT ON(task_id) * FROM history ORDER BY task_id,changed_at DESC,seq DESC
), finished AS (
 SELECT DISTINCT team_id,task_id FROM history,bounds
 WHERE completed AND changed_at >= (start_day::timestamp AT TIME ZONE 'America/La_Paz')
)
SELECT * FROM (
SELECT id,0,0 FROM teams,bounds WHERE created_at < (end_day::timestamp AT TIME ZONE 'America/La_Paz')
UNION ALL SELECT team_id,1,0 FROM finished WHERE team_id IS NOT NULL
UNION ALL SELECT team_id,0,1 FROM latest,bounds
WHERE team_id IS NOT NULL AND status <> 'done' AND due_date < end_day
) AS totals(team_id,done,overdue)
WHERE NULLIF(:'team','') IS NULL OR team_id = NULLIF(:'team','')::uuid;
