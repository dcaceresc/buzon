-- toggle_read.lua
-- Toggle read/unread on the selected email. Keybind is configurable.

local buzon = require("buzon")

local cfg = buzon.settings({
    key = {
        type        = "string",
        default     = "u",
        label       = "Toggle key",
        description = "Key to press in inbox and email_view to toggle read/unread. Takes effect after restart.",
    },
})

local function toggle(email)
    if not email then return end
    local folder = email.folder ~= "" and email.folder or "INBOX"
    if email.is_read then
        buzon.mark_unread(email.uid, email.account_id, folder)
        buzon.notify("Marked as unread")
    else
        buzon.mark_read(email.uid, email.account_id, folder)
        buzon.notify("Marked as read")
    end
end

buzon.bind_key(cfg.key, "email_view", "Toggle read/unread", toggle)
buzon.bind_key(cfg.key, "inbox", "Toggle read/unread", toggle)
