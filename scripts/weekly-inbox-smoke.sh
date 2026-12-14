#!/usr/bin/env bash
# Use disposable team members and the same PostgreSQL inbox read by the API.
set -euo pipefail
cd /opt/flowstate
compose=(docker compose -f docker-compose.prod.yml)
db=("${compose[@]}" exec -T db psql -X -qAt -v ON_ERROR_STOP=1 -U flowstate -d flowstate)
read -r team owner member done_id late_id week < <("${db[@]}" -F ' ' -c "SELECT gen_random_uuid(),gen_random_uuid(),gen_random_uuid(),gen_random_uuid(),gen_random_uuid(),date_trunc('week',now() AT TIME ZONE 'America/La_Paz')::date-7")
db+=(-v team="$team" -v owner="$owner" -v member="$member" -v done="$done_id" -v late="$late_id" -v week="$week")
cleanup() {
    "${db[@]}" <<'SQL'
BEGIN;
DELETE FROM tasks WHERE id IN (:'done',:'late');
DELETE FROM users WHERE id IN (:'owner',:'member');
DELETE FROM weekly_task_history WHERE task_id IN (:'done',:'late');
DELETE FROM weekly_report_delivery WHERE team_id=:'team';
COMMIT;
SQL
}
# The daemon must have installed its capture trigger before creating tasks.
for i in {1..30}; do
    [[ $("${db[@]}" -c "SELECT count(*) FROM pg_trigger WHERE tgrelid='tasks'::regclass AND tgname='weekly_task_change'") == 1 ]] && break
    sleep 2
done
trap cleanup EXIT
"${db[@]}" <<'SQL'
BEGIN;
INSERT INTO users(id,email,name) SELECT id,id||'@example.invalid','Prueba semanal' FROM (VALUES (:'owner'::uuid),(:'member'::uuid)) u(id);
INSERT INTO teams(id,name,slug,owner_id,created_at) VALUES (:'team','Equipo de prueba semanal',:'team',:'owner',:'week'::date);
INSERT INTO team_members(user_id,team_id,joined_at) VALUES (:'owner',:'team',:'week'::date),(:'member',:'team',:'week'::date);
INSERT INTO goals(id,title,user_id,team_id,target,unit) VALUES (:'team','Meta de prueba',:'owner',:'team',2,'tareas');
INSERT INTO tasks(id,title,user_id,goal_id,status,due_date) VALUES
(:'done','Completada',:'owner',:'team','todo',:'week'::date+3),
(:'late','Pendiente',:'owner',:'team','todo',:'week'::date+3);
UPDATE tasks SET status='done' WHERE id=:'done';
UPDATE weekly_task_history SET changed_at=(:'week'::date+4)::timestamp AT TIME ZONE 'America/La_Paz'
WHERE task_id IN (:'done',:'late');
COMMIT;
SQL
for attempt in 1 2; do
    "${compose[@]}" exec -T weekly-report bash run.sh --replay-team "$team" "$week"
    result=$("${db[@]}" <<'SQL'
SELECT count(*)||'/'||count(DISTINCT user_id)||'/'||count(*) FILTER (
 WHERE type='reminder' AND body LIKE '%Tareas completadas: 1. Tareas vencidas al cierre: 1.')
FROM notifications WHERE user_id IN (:'owner',:'member');
SQL
)
    [[ "$result" == 2/2/2 ]] || { echo "Conteo inesperado: $result"; exit 1; }
    echo "Intento $attempt: un resumen por miembro, con una completada y una vencida."
done
