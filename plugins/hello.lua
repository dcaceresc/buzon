-- hello.lua
-- A minimal example plugin that logs lifecycle events.

local buzon = require("buzon")

buzon.on("startup", function()
  buzon.log("hello plugin loaded")
end)

buzon.on("shutdown", function()
  buzon.log("hello plugin shutting down, goodbye!")
end)
