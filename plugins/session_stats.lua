-- session_stats.lua
-- Tracks emails received, read, and sent during your session.

local buzon = require("buzon")

local stats = { received = 0, read = 0, sent = 0 }

buzon.on("email_received", function(email)
    stats.received = stats.received + 1
end)

buzon.on("email_viewed", function(email)
    stats.read = stats.read + 1
end)

buzon.on("email_send_after", function()
    stats.sent = stats.sent + 1
end)

buzon.on("shutdown", function()
    buzon.log("Session stats: "
        .. stats.received .. " received, "
        .. stats.read .. " read, "
        .. stats.sent .. " sent")
end)
