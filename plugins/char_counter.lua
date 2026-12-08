-- char_counter.lua
-- Shows a live character count in the composer help bar.

local mailrail = require("mailrail")

mailrail.on("composer_updated", function(state)
    mailrail.set_status("composer", state.body_len .. " chars")
end)
