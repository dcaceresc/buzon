-- unread_counter.lua
-- Displays unread count in the inbox title bar.

local mailrail = require("mailrail")

local unread = 0

mailrail.on("email_received", function(email)
    if not email.is_read then
        unread = unread + 1
    end
    mailrail.set_status("inbox", unread .. " unread")
end)

mailrail.on("folder_changed", function(folder)
    unread = 0
    mailrail.set_status("inbox", "")
end)
