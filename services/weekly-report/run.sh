#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"
db=(psql -X -q -v ON_ERROR_STOP=1)
if [[ -n "${FLOWSTATE_DB_CONTAINER:-}" ]]; then
    db=("${DOCKER_CLI:-docker}" exec -i "$FLOWSTATE_DB_CONTAINER" sh -c 'exec psql -U "${POSTGRES_USER:-postgres}" -d "${POSTGRES_DB:-${POSTGRES_USER:-postgres}}" "$@"' sh -X -q -v ON_ERROR_STOP=1)
fi
"${db[@]}" < schema.sql
if [[ -n "${REPORT_JARS:-}" ]]; then
    streaming=(java -Xmx384m -cp "$REPORT_JARS/*" org.apache.hadoop.streaming.HadoopStreaming)
else
    streaming=("$HADOOP_HOME/bin/hadoop" jar "$HADOOP_HOME"/share/hadoop/tools/lib/hadoop-streaming-*.jar)
fi
team=""
if [[ "${1:-}" == "--replay-team" ]]; then
    team=${2:?Falta el UUID del equipo}
    [[ "$team" =~ ^[0-9a-f-]{36}$ ]] || exit 2
    requested_week=${3:?Falta la fecha de inicio}
    [[ "$requested_week" =~ ^[0-9]{4}-[0-9]{2}-[0-9]{2}$ ]] || exit 2
fi
while true; do
    week=$("${db[@]}" -Atc "SELECT week_start FROM weekly_report_cursor WHERE week_start+7 <= (now() AT TIME ZONE 'America/La_Paz')::date")
    if [[ -n "$team" ]]; then
        week=$("${db[@]}" -At -v requested="$requested_week" <<'SQL'
SELECT :'requested'::date WHERE extract(isodow FROM :'requested'::date)=1
AND :'requested'::date+7 <= (now() AT TIME ZONE 'America/La_Paz')::date;
SQL
)
        [[ -n "$week" ]] || exit 2
    fi
    if [[ -z "$week" ]]; then
        if [[ "${1:-}" == "--once" ]]; then exit 0; fi
        sleep 900
        continue
    fi
    tmp=$(mktemp -d)
    trap 'rm -rf -- "$tmp"' EXIT
    "${db[@]}" -At -F $'\t' -v week="$week" -v team="$team" < export.sql > "$tmp/input"
    reducer="$PWD/reduce.py"
    (cd "$tmp" && "${streaming[@]}" -D mapreduce.framework.name=local -D fs.defaultFS=file:/// \
        -files "$reducer" -input "$tmp/input" -output "$tmp/out" -mapper /bin/cat -reducer 'python3 reduce.py')
    cat "$tmp"/out/part-* > "$tmp/counts"
    {
        cat <<'SQL'
BEGIN;
CREATE TEMP TABLE counts(team uuid PRIMARY KEY,done bigint,overdue bigint) ON COMMIT DROP;
COPY counts FROM STDIN;
SQL
        cat "$tmp/counts"
        echo '\.'
        cat <<'SQL'
WITH recipients AS (
 INSERT INTO weekly_report_delivery
 SELECT :'week'::date,c.team,m.user_id FROM counts c JOIN team_members m ON m.team_id=c.team
 WHERE m.joined_at < ((:'week'::date+7)::timestamp AT TIME ZONE 'America/La_Paz')
 ON CONFLICT DO NOTHING RETURNING *
)
INSERT INTO notifications(user_id,type,title,body)
SELECT r.user_id,'reminder','Resumen semanal - '||t.name,
 format('Semana del %s al %s. Tareas completadas: %s. Tareas vencidas al cierre: %s.',
 r.week_start,r.week_start+6,c.done,c.overdue)
FROM recipients r JOIN counts c ON c.team=r.team_id JOIN teams t ON t.id=c.team;
UPDATE weekly_report_cursor SET week_start=week_start+7 WHERE :'team'='' AND week_start=:'week'::date;
COMMIT;
SQL
    } | "${db[@]}" -v week="$week" -v team="$team"
    rm -rf -- "$tmp"
    trap - EXIT
    if [[ -n "$team" ]]; then exit 0; fi
done
