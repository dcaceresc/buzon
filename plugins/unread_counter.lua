-- unread_counter.lua
-- Displays unread count in the inbox title bar.

local buzon = require("buzon")

local unread = 0

buzon.on("email_received", function(email)
    if not email.is_read then
        unread = unread + 1
    end
    buzon.set_status("inbox", unread .. " unread")
end)

buzon.on("folder_changed", function(folder)
    unread = 0
    buzon.set_status("inbox", "")
end)
