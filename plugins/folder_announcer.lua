-- folder_announcer.lua
-- Shows a brief notification when you switch folders.

local mailrail = require("mailrail")

mailrail.on("folder_changed", function(folder)
    mailrail.notify("Switched to " .. folder, 1)
end)
