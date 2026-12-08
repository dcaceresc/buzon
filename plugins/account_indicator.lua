-- account_indicator.lua
-- Shows which account received the email you're currently viewing.

local mailrail = require("mailrail")

mailrail.on("email_viewed", function(email)
    mailrail.set_status("email_view", "Account: " .. email.account_id)
end)
