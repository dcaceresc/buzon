-- webhook_notify.lua
-- Posts a JSON payload to a webhook URL when an email is received.

local mailrail = require("mailrail")

local WEBHOOK_URL = "https://example.com/webhook"

mailrail.on("email_received", function(email)
    local payload = '{"from":"' .. email.from .. '","subject":"' .. email.subject .. '"}'

    local res, err = mailrail.http({
        url = WEBHOOK_URL,
        method = "POST",
        headers = { ["Content-Type"] = "application/json" },
        body = payload,
    })

    if err then
        mailrail.log("webhook error: " .. err)
        return
    end

    if res.status >= 400 then
        mailrail.log("webhook returned status " .. res.status)
    end
end)
