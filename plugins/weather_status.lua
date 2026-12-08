-- weather_status.lua
-- Fetches current weather and displays it in the inbox status bar.
-- Uses the free wttr.in API (no API key required).

local mailrail = require("mailrail")

local CITY = "London"

mailrail.on("startup", function()
    local res, err = mailrail.http({
        url = "https://wttr.in/" .. CITY .. "?format=%t+%C",
    })

    if err then
        mailrail.log("weather: " .. err)
        return
    end

    if res.status == 200 then
        mailrail.set_status("inbox", res.body)
    end
end)
