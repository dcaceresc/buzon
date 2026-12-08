-- quick_label.lua
-- Demonstrates custom keyboard shortcuts with mailrail.bind_key().
-- Press ctrl+i in the inbox to show the selected email's subject.

local mailrail = require("mailrail")

mailrail.bind_key("ctrl+i", "inbox", "info", function(email)
    if email then
        mailrail.notify(email.from .. ": " .. email.subject, 3)
    end
end)
