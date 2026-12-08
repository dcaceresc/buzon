-- reply_all_warn.lua
-- Warns when sending to many recipients (possible accidental reply-all).

local buzon = require("buzon")

local threshold = 5

buzon.on("email_send_before", function(email)
    local count = 0
    for _ in email.to:gmatch("[^,]+") do
        count = count + 1
    end
    for _ in email.cc:gmatch("[^,]+") do
        count = count + 1
    end
    if count >= threshold then
        buzon.notify("Heads up: sending to " .. count .. " recipients", 3)
    end
end)
