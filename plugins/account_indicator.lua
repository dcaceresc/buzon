-- account_indicator.lua
-- Shows which account received the email you're currently viewing.

local buzon = require("buzon")

buzon.on("email_viewed", function(email)
    buzon.set_status("email_view", "Account: " .. email.account_id)
end)
