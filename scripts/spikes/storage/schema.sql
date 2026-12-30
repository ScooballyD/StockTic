-- T03.3 draft for an empty, disposable SQLite database.
-- The backend supplies explicit positions and canonical US symbols.
CREATE TABLE watchlist (
    position INT PRIMARY KEY CHECK (position BETWEEN 1 AND 20),
    symbol TEXT NOT NULL UNIQUE
        CHECK (length(symbol) > 0
               AND symbol = upper(symbol)
               AND symbol NOT GLOB '*[^!-~]*'
               AND instr(symbol, char(0)) = 0)
) STRICT;

-- The preview and the physical ticker share one configuration.
-- Toggle display_enabled alone to keep brightness and speed across off/on.
CREATE TABLE display_settings (
    id INT PRIMARY KEY CHECK (id = 1),
    display_enabled INT NOT NULL CHECK (display_enabled IN (0, 1)),
    brightness_percent INT NOT NULL CHECK (brightness_percent BETWEEN 1 AND 100),
    -- Zero would introduce a pause mode. Speed stays positive even when off.
    scroll_pixels_per_second INT NOT NULL CHECK (scroll_pixels_per_second > 0)
) STRICT;
