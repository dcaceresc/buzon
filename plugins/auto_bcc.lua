-- auto_bcc.lua
-- Automatically adds a BCC address to every email you compose.
-- Change the address below to your own archive/backup address.

local buzon = require("buzon")

local bcc_address = "archive@example.com"

buzon.on("composer_updated", function(state)
    if state.bcc == "" then
        buzon.set_compose_field("bcc", bcc_address)
    end
end)
