-- session_stats.lua
-- Tracks emails received, read, and sent during your session.

local mailrail = require("mailrail")

local stats = { received = 0, read = 0, sent = 0 }

mailrail.on("email_received", function(email)
    stats.received = stats.received + 1
end)

mailrail.on("email_viewed", function(email)
    stats.read = stats.read + 1
end)

mailrail.on("email_send_after", function()
    stats.sent = stats.sent + 1
end)

mailrail.on("shutdown", function()
    mailrail.log("Session stats: "
        .. stats.received .. " received, "
        .. stats.read .. " read, "
        .. stats.sent .. " sent")
end)
