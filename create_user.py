
from werkzeug.security import generate_password_hash
from backend.database import get_db


def create_user(username, password, roles):

    db = get_db()

    try:
        cursor = db.execute(
            """
            INSERT INTO users (username, password_hash)
            VALUES (?, ?)
            """,
            (username, generate_password_hash(password))
        )

        user_id = cursor.lastrowid

        for role in roles:
            db.execute("""
                INSERT INTO user_roles (user_id, role_id)
                SELECT ?, id FROM roles WHERE name = ?
            """, (user_id, role))

        db.commit()
        print(f"Created user: {username}")

    except Exception:
        db.rollback()
        raise

    finally:
        db.close()


if __name__ == "__main__":
    create_user("lc9", " ", ["participant", "admin"])
