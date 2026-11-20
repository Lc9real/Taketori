from backend.database import get_db


def get_participant_statistics():
    db = get_db()

    try:
        rows = db.execute("""
            SELECT
                u.id AS participant_id,
                u.username,

                COUNT(DISTINCT s.id) AS total_sessions,
                COUNT(t.id) AS total_numbers,

                ROUND(AVG(t.accuracy), 2) AS average_accuracy,

                ROUND(
                    100.0 * SUM(CASE WHEN t.correct = 1 THEN 1 ELSE 0 END)
                    / NULLIF(COUNT(t.id), 0),
                    2
                ) AS exact_recall_rate,

                ROUND(AVG(t.learning_time_ms), 0)
                    AS average_learning_time,

                ROUND(AVG(t.recall_time_ms), 0)
                    AS average_recall_time

            FROM users u

            LEFT JOIN sessions s
                ON s.user_id = u.id
                AND s.status = 'completed'

            LEFT JOIN trials t
                ON t.session_id = s.id

            WHERE EXISTS (
                SELECT 1
                FROM user_roles ur
                JOIN roles r ON r.id = ur.role_id
                WHERE ur.user_id = u.id
                AND r.name = 'participant'
            )

            GROUP BY u.id, u.username
            ORDER BY u.username
        """).fetchall()

        return [dict(row) for row in rows]

    finally:
        db.close()


def get_session_progress():
    db = get_db()

    try:
        rows = db.execute("""
            SELECT
                u.id AS participant_id,
                u.username,
                s.id AS session_id,
                s.started_at,

                ROUND(AVG(t.accuracy), 2) AS average_accuracy,

                ROUND(
                    100.0 * SUM(
                        CASE WHEN t.correct = 1 THEN 1 ELSE 0 END
                    ) / NULLIF(COUNT(t.id), 0),
                    2
                ) AS exact_recall_rate,

                ROUND(AVG(t.learning_time_ms), 0)
                    AS average_learning_time,

                ROUND(AVG(t.recall_time_ms), 0)
                    AS average_recall_time

            FROM sessions s

            JOIN users u ON u.id = s.user_id
            JOIN trials t ON t.session_id = s.id

            WHERE s.status = 'completed'

            GROUP BY
                u.id, u.username, s.id, s.started_at

            ORDER BY s.started_at ASC
        """).fetchall()

        return [dict(row) for row in rows]

    finally:
        db.close()