-- quick_label.lua
-- Demonstrates custom keyboard shortcuts with buzon.bind_key().
-- Press ctrl+i in the inbox to show the selected email's subject.

local buzon = require("buzon")

buzon.bind_key("ctrl+i", "inbox", "info", function(email)
    if email then
        buzon.notify(email.from .. ": " .. email.subject, 3)
    end
end)
