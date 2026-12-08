-- send_logger.lua
-- Logs every email you send for personal record-keeping.

local buzon = require("buzon")

buzon.on("email_send_before", function(email)
    buzon.log("Sending to: " .. email.to .. " | Subject: " .. email.subject)
end)

buzon.on("email_send_after", function()
    buzon.notify("Email sent successfully!", 3)
end)
