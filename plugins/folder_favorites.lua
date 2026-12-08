-- folder_favorites.lua
-- Tracks your most visited folders and logs the top 3 on shutdown.

local mailrail = require("mailrail")

local visits = {}

mailrail.on("folder_changed", function(folder)
    visits[folder] = (visits[folder] or 0) + 1
end)

mailrail.on("shutdown", function()
    -- Sort folders by visit count.
    local sorted = {}
    for folder, count in pairs(visits) do
        table.insert(sorted, { name = folder, count = count })
    end
    table.sort(sorted, function(a, b) return a.count > b.count end)

    local top = {}
    for i = 1, math.min(3, #sorted) do
        table.insert(top, sorted[i].name .. "(" .. sorted[i].count .. ")")
    end
    if #top > 0 then
        mailrail.log("Top folders: " .. table.concat(top, ", "))
    end
end)
