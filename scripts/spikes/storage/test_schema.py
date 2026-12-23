"""Check the draft schema against an isolated in-memory database."""

import sqlite3
import unittest
from pathlib import Path


class SchemaTests(unittest.TestCase):
    def setUp(self):
        self.db = sqlite3.connect(":memory:")
        self.addCleanup(self.db.close)
        schema = Path(__file__).with_name("schema.sql")
        self.db.executescript(schema.read_text(encoding="utf-8"))

    def test_watchlist_limits(self):
        insert = "INSERT INTO watchlist (position, symbol) VALUES (?, ?)"
        self.db.execute(insert, (1, "BRK.B"))
        self.db.execute(insert, (20, "TEST"))
        for row in [
            (0, "LOW"), (21, "HIGH"), (1, "DUP"), (2, "BRK.B"),
            (2, ""), (2, "lower"), (2, "A B"), (2, "A\0B"),
        ]:
            with self.subTest(row=row), self.assertRaises(sqlite3.IntegrityError):
                self.db.execute(insert, row)

    def test_display_settings(self):
        self.db.execute("INSERT INTO display_settings VALUES (1, 1, 45, 30)")
        with self.assertRaises(sqlite3.IntegrityError):
            self.db.execute("INSERT INTO display_settings VALUES (2, 1, 45, 30)")

        for enabled in (0, 1):
            self.db.execute("UPDATE display_settings SET display_enabled = ?", (enabled,))
            for change in [
                "display_enabled = 2",
                "brightness_percent = 0",
                "brightness_percent = 101",
                "scroll_pixels_per_second = 0",
                "scroll_pixels_per_second = -1",
                "scroll_pixels_per_second = 1.5",
            ]:
                with self.subTest(enabled=enabled, change=change), self.assertRaises(
                    sqlite3.IntegrityError
                ):
                    self.db.execute(f"UPDATE display_settings SET {change}")
            row = self.db.execute(
                "SELECT display_enabled, brightness_percent, scroll_pixels_per_second "
                "FROM display_settings"
            ).fetchone()
            self.assertEqual(row, (enabled, 45, 30))


if __name__ == "__main__":
    unittest.main()
