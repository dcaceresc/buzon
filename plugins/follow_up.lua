-- follow_up.lua
-- Press F on an email to remind yourself to follow up on it. A badge in the
-- corner counts open follow-ups, mailrail lists the ones that are due when it
-- starts, and replying to the thread clears the reminder automatically.

local mailrail = require("mailrail")

local cfg = mailrail.settings({
    key = {
        type        = "string",
        default     = "F",
        label       = "Follow-up key",
        description = "Key to toggle a follow-up in the inbox and email view. Takes effect after restart.",
    },
    days = {
        type        = "number",
        default     = 3,
        label       = "Remind after (days)",
        description = "How many days from now a new follow-up becomes due.",
    },
})

local PREFIX = "fu:"

-- Days since 1970-01-01 for a civil date (Howard Hinnant's algorithm), so
-- due dates can be compared without the os library.
local function day_number(y, m, d)
    if m <= 2 then y = y - 1 end
    local era = math.floor(y / 400)
    local yoe = y - era * 400
    local doy = math.floor((153 * ((m + 9) % 12) + 2) / 5) + d - 1
    local doe = yoe * 365 + math.floor(yoe / 4) - math.floor(yoe / 100) + doy
    return era * 146097 + doe - 719468
end

local function today()
    local y, m, d = mailrail.time("2006-01-02"):match("(%d+)-(%d+)-(%d+)")
    return day_number(tonumber(y), tonumber(m), tonumber(d))
end

local function key_for(email)
    return PREFIX .. email.account_id .. ":" .. tostring(email.uid)
end

local function load_all()
    local items = {}
    for _, k in ipairs(mailrail.store_keys()) do
        if k:sub(1, #PREFIX) == PREFIX then
            local v = mailrail.store_get(k) or ""
            local due, from, subject = v:match("^(%-?%d+)\t([^\t]*)\t(.*)$")
            if due then
                items[#items + 1] = { key = k, due = tonumber(due), from = from, subject = subject }
            end
        end
    end
    table.sort(items, function(a, b) return a.due < b.due end)
    return items
end

local function when(due, now)
    local diff = due - now
    if diff > 1 then return "in " .. diff .. " days" end
    if diff == 1 then return "tomorrow" end
    if diff == 0 then return "today" end
    return (-diff) .. "d overdue"
end

local function short_from(from)
    return from:match("^%s*\"?([^\"<]-)\"?%s*<") or from
end

local function refresh_badge()
    local items, now, due = load_all(), today(), 0
    for _, it in ipairs(items) do
        if it.due <= now then due = due + 1 end
    end
    if #items == 0 then
        mailrail.ui.add_component("follow_up", "", "bottom_right")
        return
    end
    local badge = due > 0
        and mailrail.style(" ⚑ " .. due .. " due ", { bg = "208", color = "#000000", bold = true })
            .. mailrail.style(" " .. #items .. " follow-up" .. (#items == 1 and "" or "s") .. " ", { color = "245" })
        or mailrail.style(" ⚑ " .. #items .. " follow-up" .. (#items == 1 and "" or "s") .. " ", { color = "245" })
    mailrail.ui.add_component("follow_up", badge, "bottom_right")
end

local function toggle(email)
    if not email then return end
    local k = key_for(email)
    if mailrail.store_get(k) then
        mailrail.store_delete(k)
        mailrail.notify("Follow-up cleared", { title = email.subject, duration = 2 })
    else
        local days = math.max(0, math.floor(cfg.days))
        local subject = (email.subject or ""):gsub("[\t\n]", " ")
        local from = (email.from or ""):gsub("[\t\n]", " ")
        mailrail.store_set(k, (today() + days) .. "\t" .. from .. "\t" .. subject)
        mailrail.notify("Follow up " .. when(today() + days, today()), { title = "⚑ " .. subject, duration = 3 })
    end
    refresh_badge()
end

mailrail.bind_key(cfg.key, "inbox", "follow up", toggle)
mailrail.bind_key(cfg.key, "email_view", "follow up", toggle)

mailrail.on("startup", function()
    refresh_badge()
    local now, lines = today(), {}
    for _, it in ipairs(load_all()) do
        if it.due <= now and #lines < 5 then
            lines[#lines + 1] = "• " .. it.subject .. " — " .. short_from(it.from) .. " (" .. when(it.due, now) .. ")"
        end
    end
    if #lines > 0 then
        mailrail.notify(table.concat(lines, "\n"), { title = "⚑ Follow-ups due", kind = "warning", duration = 10 })
    end
end)

mailrail.on("email_viewed", function(email)
    local v = mailrail.store_get(key_for(email))
    local due = v and tonumber(v:match("^(%-?%d+)"))
    mailrail.set_status("email_view", due and ("⚑ follow up " .. when(due, today())) or "")
end)

local function normalize(subject)
    local s = subject:lower()
    repeat
        local before = s
        s = s:gsub("^%s*re%s*:%s*", ""):gsub("^%s*fwd?%s*:%s*", "")
    until s == before
    return (s:gsub("%s+$", ""))
end

-- Replying to a thread you are following up on means you did it.
mailrail.on("email_send_after", function(msg)
    local subject = normalize(msg.subject or "")
    if subject == "" then return end
    for _, it in ipairs(load_all()) do
        if normalize(it.subject) == subject then
            mailrail.store_delete(it.key)
            mailrail.notify("Follow-up done ✓", { title = it.subject, duration = 3 })
        end
    end
    refresh_badge()
end)
