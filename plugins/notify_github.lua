-- notify_github.lua
-- Shows a notification when emails from GitHub arrive.

local mailrail = require("mailrail")

mailrail.on("email_received", function(email)
    if email.from:match("github%.com") then
        mailrail.notify("GitHub: " .. email.subject, 3)
    end
end)
