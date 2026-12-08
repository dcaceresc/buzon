-- domain_filter.lua
-- Highlights emails from specific domains with a notification.
-- Useful for filtering work vs. personal emails.

local mailrail = require("mailrail")

local watched_domains = {
    "company.com",
    "work.org",
}

mailrail.on("email_received", function(email)
    for _, domain in ipairs(watched_domains) do
        if email.from:match("@" .. domain:gsub("%.", "%%.") .. "$") then
            mailrail.notify("Work email: " .. email.subject, 2)
            return
        end
    end
end)
