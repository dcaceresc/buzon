-- notify_github.lua
-- Shows a notification when emails from GitHub arrive.

local buzon = require("buzon")

buzon.on("email_received", function(email)
    if email.from:match("github%.com") then
        buzon.notify("GitHub: " .. email.subject, 3)
    end
end)
