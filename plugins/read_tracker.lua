-- read_tracker.lua
-- Displays a running count of emails you've read this session.

local mailrail = require("mailrail")

local read_count = 0

mailrail.on("email_viewed", function(email)
    read_count = read_count + 1
    mailrail.set_status("email_view", read_count .. " read this session")
end)
