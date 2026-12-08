-- char_counter.lua
-- Shows a live character count in the composer help bar.

local buzon = require("buzon")

buzon.on("composer_updated", function(state)
    buzon.set_status("composer", state.body_len .. " chars")
end)
