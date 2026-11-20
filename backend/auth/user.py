
from flask_login import UserMixin
from backend.database import get_db


class User(UserMixin):

    def __init__(self, id, username):
        self.id = id
        self.username = username

    @staticmethod
    def get(user_id):
        db = get_db()

        user = db.execute(
            "SELECT id, username FROM users WHERE id = ?",
            (user_id,)
        ).fetchone()

        db.close()

        if user:
            return User(user["id"], user["username"])

        return None

    def has_role(self, role):
        db = get_db()

        result = db.execute("""
            SELECT 1
            FROM user_roles ur
            JOIN roles r ON ur.role_id = r.id
            WHERE ur.user_id = ?
            AND r.name = ?
        """, (self.id, role)).fetchone()

        db.close()

        return result is not None
