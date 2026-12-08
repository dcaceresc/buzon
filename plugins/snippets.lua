-- snippets.lua
-- Reusable text snippets for the composer. Press ctrl+t, type a snippet name
-- (or the start of one) and it is added to your email. Snippets can use
-- {first} (recipient's first name), {date} and {time}.
--
--   name            insert a snippet
--   +name text...   save a snippet (write \n for a new line)
--   -name           delete a snippet
--   ?               list your snippets

local mailrail = require("mailrail")

local cfg = mailrail.settings({
    key = {
        type        = "string",
        default     = "ctrl+t",
        label       = "Snippet key",
        description = "Key that opens the snippet prompt in the composer. Takes effect after restart.",
    },
})

local PREFIX = "s:"

if not mailrail.store_get("_seeded") then
    local defaults = {
        thanks  = "Thanks so much, I really appreciate it!",
        ack     = "Hi {first},\n\nGot it, thanks. I'll take a look and get back to you soon.\n",
        times   = "Would any of these times work for a quick call?\n\n- \n- \n- \n",
        signoff = "\nBest,\n",
    }
    for name, text in pairs(defaults) do
        mailrail.store_set(PREFIX .. name, text)
    end
    mailrail.store_set("_seeded", "1")
end

local function names()
    local out = {}
    for _, k in ipairs(mailrail.store_keys()) do
        if k:sub(1, #PREFIX) == PREFIX then out[#out + 1] = k:sub(#PREFIX + 1) end
    end
    return out
end

local function first_name(to)
    local first = to:match("^%s*([^,]+)") or ""
    local name = first:match("^\"?([^\"<]-)\"?%s*<") or ""
    name = name:match("^%s*([^%s]+)") or first:match("^%s*([^@%s%.<_]+)") or ""
    return name:sub(1, 1):upper() .. name:sub(2)
end

local function lookup(query)
    local exact = mailrail.store_get(PREFIX .. query)
    if exact then return query, exact end
    local match
    for _, n in ipairs(names()) do
        if n:sub(1, #query) == query then
            if match then return nil end
            match = n
        end
    end
    if match then return match, mailrail.store_get(PREFIX .. match) end
end

local function expand(text, state)
    local first = first_name(state.to or "")
    local vars = {
        first = first ~= "" and first or "there",
        date  = mailrail.time("Monday, January 2"),
        time  = mailrail.time("15:04"),
    }
    return (text:gsub("{(%a+)}", function(v) return vars[v] end))
end

mailrail.bind_key(cfg.key, "composer", "snippets", function(state)
    mailrail.prompt("Snippet name  ·  +name text to save  ·  -name to delete  ·  ? to list", function(input)
        input = input:gsub("^%s+", ""):gsub("%s+$", "")
        if input == "" then return end

        if input == "?" then
            local list = names()
            table.sort(list)
            mailrail.notify(#list > 0 and table.concat(list, "  ·  ") or "No snippets yet. Save one with +name text",
                { title = "Snippets", duration = 6 })
            return
        end

        local save_name, save_text = input:match("^%+([%w_%-]+)%s+(.+)$")
        if save_name then
            mailrail.store_set(PREFIX .. save_name, (save_text:gsub("\\n", "\n")))
            mailrail.notify("Saved snippet “" .. save_name .. "”", 2)
            return
        end

        local del = input:match("^%-([%w_%-]+)$")
        if del then
            if mailrail.store_get(PREFIX .. del) then
                mailrail.store_delete(PREFIX .. del)
                mailrail.notify("Deleted snippet “" .. del .. "”", 2)
            else
                mailrail.notify("No snippet named “" .. del .. "”", { kind = "warning", duration = 2 })
            end
            return
        end

        local name, text = lookup(input)
        if not name then
            mailrail.notify("No single snippet matches “" .. input .. "”. Type ? to list them.", { kind = "warning", duration = 3 })
            return
        end
        local body = state.body or ""
        local sep = (body == "" or body:sub(-1) == "\n") and "" or "\n"
        mailrail.set_compose_field("body", body .. sep .. expand(text, state))
    end)
end)
