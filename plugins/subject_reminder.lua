-- subject_reminder.lua
-- Warns you if you're composing an email without a subject line.

local buzon = require("buzon")

buzon.on("email_send_before", function(email)
    if email.subject == "" then
        buzon.notify("Warning: no subject line!", 3)
    end
end)
