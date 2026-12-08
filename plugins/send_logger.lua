-- send_logger.lua
-- Logs every email you send for personal record-keeping.

local mailrail = require("mailrail")

mailrail.on("email_send_before", function(email)
    mailrail.log("Sending to: " .. email.to .. " | Subject: " .. email.subject)
end)

mailrail.on("email_send_after", function()
    mailrail.notify("Email sent successfully!", 3)
end)
