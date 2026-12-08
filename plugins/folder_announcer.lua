-- folder_announcer.lua
-- Shows a brief notification when you switch folders.

local buzon = require("buzon")

buzon.on("folder_changed", function(folder)
    buzon.notify("Switched to " .. folder, 1)
end)
