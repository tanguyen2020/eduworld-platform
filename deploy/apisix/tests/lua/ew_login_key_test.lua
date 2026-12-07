-- F004 T044 (F004-AC-28, TC-AUTH-099/100 gateway part) — ew-login-key with the portal profile of routes.yaml
-- (fields username/identifier, per device_id, per normalized username, global): the 11th login of one username
-- from different devices is 429 RATE_LIMITED, other users behind the same IP are not limited (R30), the body
-- (password) is never logged, and the plugin has no response phase (Set-Cookie of core-api passes untouched).
-- Real resty.limit.count on the shared dict ew-login-limit; each test uses its own `name` so counters do not mix.
local T = _G.T
local core = require("apisix.core")
local cjson = require("cjson")
local dir = arg[0]:match("^(.*)/[^/]+$")
local plugin = dofile(dir .. "/../../plugins/ew-login-key.lua")

-- portal profile of deploy/apisix/routes/routes.yaml (counts of routes/env/local.env, portal_login_rate); the global
-- window is 60 s here instead of 1 s so the test cannot straddle a window edge.
local function portal(name, over)
    local c = { fields = { "username", "identifier" }, device_field = "device_id", secret_env = "EW_TEST_LOGIN_KEY_SECRET",
        max_body = 4096, device_count = 10, user_count = 10, window = 60, global_count = 1000, global_window = 60,
        global_code = "RATE_LIMITED", dict = "ew-login-limit", name = name }
    for k, v in pairs(over or {}) do
        c[k] = v
    end
    return c
end

local n = 0
local function uid(prefix)
    n = n + 1
    return string.format("%s-%d-%d", prefix, ngx.now() * 1000, n)
end

local function login(c, body, headers)
    core.reset("POST", headers or {}, cjson.encode(body))
    local ctx = { var = {} }
    local status, problem = plugin.access(c, ctx)
    return status, problem, ctx
end

T.test("ew-login-key portal: schema of the portal profile", function()
    T.ok(plugin.check_schema(portal("portal-login")), "portal profile")
end)

T.test("ew-login-key portal: 11th login of one normalized username from 11 devices → 429 RATE_LIMITED", function()
    local c = portal(uid("p-user"))
    local user = uid("Co.Lan")
    for i = 1, 10 do
        local variant = (i % 2 == 0) and string.upper(user) or ("  " .. user .. " ")
        local status = login(c, { username = variant, password = "x" }, { ["X-Device-Id"] = uid("dev") })
        T.eq(status, nil, "login " .. i)
    end
    local status, problem = login(c, { username = user:lower(), password = "x" }, { ["X-Device-Id"] = uid("dev") })
    T.eq(status, 429, "11th login")
    T.eq(problem.code, "RATE_LIMITED", "code")
    local h = core.response_headers()
    T.eq(h["Content-Type"], "application/problem+json", "problem json")
    T.eq(h["RateLimit-Limit"], "10", "limit header")
    T.ok(tonumber(h["Retry-After"]) >= 60, "Retry-After ≥ window")
    -- Same school NAT IP (the plugin has no IP at all): another user on another device goes through.
    T.eq(login(c, { username = uid("other"), password = "x" }, { ["X-Device-Id"] = uid("dev") }), nil, "other user not limited")
end)

T.test("ew-login-key portal: device_id from the body (no header) limits 11 different usernames", function()
    local c = portal(uid("p-dev"))
    local device = uid("dev")
    for i = 1, 10 do
        T.eq(login(c, { username = uid("u"), password = "x", device_id = device }), nil, "login " .. i)
    end
    local status, problem = login(c, { username = uid("u"), password = "x", device_id = device })
    T.eq(status, 429, "11th from one device")
    T.eq(problem.code, "RATE_LIMITED", "code")
end)

T.test("ew-login-key portal: password:forgot counts the identifier like a username", function()
    local c = portal(uid("p-forgot"), { user_count = 3, device_count = 10, window = 3600 })
    local who = uid("ID")
    for i = 1, 3 do
        T.eq(login(c, { identifier = who }, { ["X-Device-Id"] = uid("dev") }), nil, "forgot " .. i)
    end
    T.eq(login(c, { identifier = who:lower() }, { ["X-Device-Id"] = uid("dev") }), 429, "4th for one identifier")
end)

T.test("ew-login-key portal_forgot: 10 forgot requests per device_id per hour, identifiers apart", function()
    local c = portal(uid("p-forgot-dev"), { fields = { "identifier" }, user_count = 3, device_count = 10, window = 3600 })
    local device = uid("dev")
    for i = 1, 10 do
        T.eq(login(c, { identifier = uid("who"), device_id = device }), nil, "forgot " .. i)
    end
    local status, problem = login(c, { identifier = uid("who"), device_id = device })
    T.eq(status, 429, "11th from one device in the hour")
    T.eq(problem.code, "RATE_LIMITED", "code")
    T.ok(tonumber(core.response_headers()["Retry-After"]) >= 3600, "Retry-After ≥ the hour window")
    T.eq(login(c, { identifier = uid("who"), device_id = uid("dev") }), nil, "another device")
    -- A username field is not the forgot identifier: the forgot profile only reads `identifier`.
    local _, _, ctx = login(c, { username = uid("u"), device_id = uid("dev") })
    T.eq(ctx.var.ew_login_user_hash, nil, "no identifier → no per-account counter")
end)

T.test("ew-login-key portal_refresh: no body; 31st refresh of one X-Device-Id in a minute → 429; other devices pass", function()
    local c = portal(uid("p-refresh"), { fields = {}, device_count = 30 })
    local device = uid("dev")
    local function refresh(dev)
        core.reset("POST", dev and { ["X-Device-Id"] = dev } or {}, nil)
        return plugin.access(c, { var = {} })
    end
    for i = 1, 30 do
        T.eq(refresh(device), nil, "refresh " .. i .. " (many tabs of one browser)")
    end
    local status, problem = refresh(device)
    T.eq(status, 429, "31st refresh")
    T.eq(problem.code, "RATE_LIMITED", "code")
    T.eq(refresh(uid("dev")), nil, "another browser behind the same NAT")
    T.eq(refresh(nil), nil, "no device id: only the global counter applies")
end)

T.test("ew-login-key portal: global threshold answers 429 with the portal code", function()
    local c = portal(uid("p-global"), { global_count = 3 })
    for i = 1, 3 do
        T.eq(login(c, { username = uid("g"), password = "x" }, { ["X-Device-Id"] = uid("dev") }), nil, "login " .. i)
    end
    local status, problem = login(c, { username = uid("g"), password = "x" }, { ["X-Device-Id"] = uid("dev") })
    T.eq(status, 429, "over the global threshold")
    T.eq(problem.code, "RATE_LIMITED", "portal global_code")
end)

T.test("ew-login-key: password and username never logged; only an HMAC of the username is kept", function()
    core.log_lines = {}
    local secret, user = "Pw-" .. uid("s"), uid("log.user")
    local _, _, ctx = login(portal(uid("p-log")), { username = user, password = secret }, { ["X-Device-Id"] = uid("dev") })
    T.ok(type(ctx.var.ew_login_user_hash) == "string" and #ctx.var.ew_login_user_hash == 64, "HMAC-SHA256 hex")
    T.ok(not ctx.var.ew_login_user_hash:find(user, 1, true), "hash is not the username")
    for _, l in ipairs(core.log_lines) do
        T.ok(not l:find(secret, 1, true) and not l:find(user, 1, true), "log line leaks the body: " .. l)
    end
end)

T.test("ew-login-key: body over max_body → 413", function()
    local status = login(portal(uid("p-big"), { max_body = 256 }), { username = "u", password = string.rep("x", 300) })
    T.eq(status, 413, "too large")
end)

T.test("ew-login-key: no response phase, never sets or strips Set-Cookie", function()
    T.eq(plugin.header_filter, nil, "no header_filter phase")
    T.eq(plugin.body_filter, nil, "no body_filter phase")
    login(portal(uid("p-cookie")), { username = uid("c"), password = "x" }, { ["X-Device-Id"] = uid("dev") })
    for k in pairs(core.response_headers()) do
        T.ok(k:lower() ~= "set-cookie", "plugin set " .. k)
    end
end)

T.test("portal route plugins: none has a response phase, so the Set-Cookie of core-api reaches the browser", function()
    for _, name in ipairs({ "ew-login-key", "ew-api-rate", "ew-tenant-header" }) do
        local p = dofile(dir .. "/../../plugins/" .. name .. ".lua")
        T.eq(p.header_filter, nil, name .. " header_filter")
        T.eq(p.body_filter, nil, name .. " body_filter")
    end
end)
