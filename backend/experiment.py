import random
from backend.database import get_db


def start_session(user_id):
    numbers = random.sample(range(10_000_000, 100_000_000), 2)

    db = get_db()

    try:
        cursor = db.execute(
            """
            INSERT INTO sessions (user_id, started_at, status)
            VALUES (?, CURRENT_TIMESTAMP, 'in_progress')
            """,
            (user_id,)
        )

        session_id = cursor.lastrowid

        for trial_number, number in enumerate(numbers, start=1):
            db.execute(
                """
                INSERT INTO trials
                    (session_id, trial_number, presented_number)
                VALUES (?, ?, ?)
                """,
                (session_id, trial_number, number)
            )

        db.commit()
        return session_id, numbers[0]

    except Exception:
        db.rollback()
        raise

    finally:
        db.close()


def get_second_number(session_id, user_id):
    db = get_db()

    try:
        session = db.execute(
            """
            SELECT id
            FROM sessions
            WHERE id = ? AND user_id = ? AND status = 'in_progress'
            """,
            (session_id, user_id)
        ).fetchone()

        if not session:
            return None

        result = db.execute(
            """
            SELECT presented_number
            FROM trials
            WHERE session_id = ? AND trial_number = 2
            """,
            (session_id,)
        ).fetchone()

        return result["presented_number"] if result else None

    finally:
        db.close()


def complete_session(session_id, user_id, answers, timings):
    db = get_db()

    try:
        session = db.execute(
            """
            SELECT id
            FROM sessions
            WHERE id = ? AND user_id = ? AND status = 'in_progress'
            """,
            (session_id, user_id)
        ).fetchone()

        if not session:
            return False

        for trial_number in (1, 2):
            answer = answers[trial_number - 1]
            learning_time = timings["learning"][trial_number - 1]
            recall_time = timings["recall"][trial_number - 1]

            original = db.execute(
                """
                SELECT presented_number
                FROM trials
                WHERE session_id = ? AND trial_number = ?
                """,
                (session_id, trial_number)
            ).fetchone()

            if original is None:
                return False

            original_number = str(original["presented_number"]).zfill(8)
            answer = str(answer).zfill(8)

            correct_digits = sum(
                a == b
                for a, b in zip(original_number, answer)
            )

            accuracy = correct_digits / 8 * 100

            db.execute(
                """
                UPDATE trials
                SET recalled_number = ?,
                    correct = ?,
                    correct_digits = ?,
                    accuracy = ?,
                    learning_time_ms = ?,
                    recall_time_ms = ?
                WHERE session_id = ? AND trial_number = ?
                """,
                (
                    answer,
                    int(correct_digits == 8),
                    correct_digits,
                    accuracy,
                    learning_time,
                    recall_time,
                    session_id,
                    trial_number
                )
            )

        db.execute(
            """
            UPDATE sessions
            SET completed_at = CURRENT_TIMESTAMP,
                status = 'completed'
            WHERE id = ?
            """,
            (session_id,)
        )

        db.commit()
        return True

    except Exception:
        db.rollback()
        raise

    finally:
        db.close()