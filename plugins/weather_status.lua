-- weather_status.lua
-- Fetches current weather and displays it in the inbox status bar.
-- Uses the free wttr.in API (no API key required).

local buzon = require("buzon")

local CITY = "London"

buzon.on("startup", function()
    local res, err = buzon.http({
        url = "https://wttr.in/" .. CITY .. "?format=%t+%C",
    })

    if err then
        buzon.log("weather: " .. err)
        return
    end

    if res.status == 200 then
        buzon.set_status("inbox", res.body)
    end
end)
