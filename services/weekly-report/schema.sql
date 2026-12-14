BEGIN;
CREATE TABLE IF NOT EXISTS weekly_report_cursor (
    singleton boolean PRIMARY KEY CHECK (singleton),
    week_start date NOT NULL
);
CREATE TABLE IF NOT EXISTS weekly_task_history (
    seq bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    changed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    task_id uuid NOT NULL,
    team_id uuid,
    status text,
    due_date date,
    completed boolean NOT NULL
);
CREATE INDEX IF NOT EXISTS weekly_task_history_lookup ON weekly_task_history(task_id, changed_at DESC, seq DESC);
CREATE TABLE IF NOT EXISTS weekly_report_delivery (
    week_start date NOT NULL, team_id uuid NOT NULL, user_id uuid NOT NULL,
    PRIMARY KEY(week_start, team_id, user_id)
);

CREATE OR REPLACE FUNCTION record_weekly_task() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE target_team uuid;
DECLARE finished boolean := false;
BEGIN
    IF TG_OP <> 'DELETE' THEN
        SELECT g.team_id INTO target_team FROM goals g
        JOIN team_members m ON m.team_id=g.team_id AND m.user_id=NEW.user_id
        WHERE g.id=NEW.goal_id AND g.user_id=NEW.user_id;
        finished := NEW.status='done' AND (TG_OP='INSERT' OR OLD.status IS DISTINCT FROM 'done');
        IF TG_OP='UPDATE' AND (NEW.status,NEW.goal_id,NEW.due_date) IS NOT DISTINCT FROM
                              (OLD.status,OLD.goal_id,OLD.due_date) THEN RETURN NULL; END IF;
    END IF;
    IF target_team IS NOT NULL OR (TG_OP <> 'INSERT' AND EXISTS
        (SELECT 1 FROM weekly_task_history WHERE task_id=OLD.id)) THEN
        INSERT INTO weekly_task_history(task_id,team_id,status,due_date,completed)
        VALUES (COALESCE(NEW.id,OLD.id),target_team,NEW.status,NEW.due_date,finished);
    END IF;
    RETURN NULL;
END $$;

LOCK TABLE tasks IN SHARE ROW EXCLUSIVE MODE;
INSERT INTO weekly_task_history(task_id,team_id,status,due_date,completed)
SELECT t.id,g.team_id,t.status,t.due_date,false FROM tasks t
JOIN goals g ON g.id=t.goal_id AND g.user_id=t.user_id
JOIN team_members m ON m.team_id=g.team_id AND m.user_id=t.user_id
WHERE NOT EXISTS (SELECT 1 FROM weekly_report_cursor);
INSERT INTO weekly_report_cursor VALUES
(true,date_trunc('week',now() AT TIME ZONE 'America/La_Paz')::date) ON CONFLICT DO NOTHING;
CREATE OR REPLACE TRIGGER weekly_task_change AFTER INSERT OR UPDATE OR DELETE ON tasks
FOR EACH ROW EXECUTE FUNCTION record_weekly_task();
COMMIT;
