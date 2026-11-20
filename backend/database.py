
import sqlite3
from pathlib import Path
import config


def get_db():
    db_path = Path(config.DATABASE_PATH)

    db_path.parent.mkdir(parents=True, exist_ok=True)

    connection = sqlite3.connect(db_path)
    connection.row_factory = sqlite3.Row
    connection.execute("PRAGMA foreign_keys = ON")

    return connection


def init_db():
    db = get_db()

    schema_path = Path(config.SCHEMA_PATH)

    with open(schema_path, "r", encoding="utf-8") as file:
        db.executescript(file.read())

    db.close()


if __name__ == "__main__":
    init_db()
    print("Database initialized successfully!")
