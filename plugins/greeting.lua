-- greeting.lua
-- Shows a random motivational greeting on startup.

local buzon = require("buzon")

local greetings = {
    "Ready to tackle your inbox!",
    "Let's get through those emails.",
    "Inbox zero awaits!",
    "You've got mail... probably.",
    "Time to reply to that email from last week.",
    "Email: the original social network.",
}

buzon.on("startup", function()
    local pick = greetings[math.random(#greetings)]
    buzon.notify(pick, 3)
end)
