-- hello.lua
-- A minimal example plugin that logs lifecycle events.

local mailrail = require("mailrail")

mailrail.on("startup", function()
  mailrail.log("hello plugin loaded")
end)

mailrail.on("shutdown", function()
  mailrail.log("hello plugin shutting down, goodbye!")
end)
