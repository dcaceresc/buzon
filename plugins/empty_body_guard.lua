-- empty_body_guard.lua
-- Warns before sending an email with an empty body.

local buzon = require("buzon")

buzon.on("composer_updated", function(state)
    if state.body_len == 0 and state.to ~= "" then
        buzon.set_status("composer", "Email body is empty")
    end
end)
