-- F004 T046 — ew-api-rate profiles (API_DESIGN §8): per user `sub`, per profile, reads and writes apart, optional
-- path segment in the key (CSV import per school), fixed window, 429 Problem Details, never per client IP (R30).
local T = _G.T
local core = require("apisix.core")
local redis = require("resty.redis")
local dir = arg[0]:match("^(.*)/[^/]+$")
local plugin = dofile(dir .. "/../../plugins/ew-api-rate.lua")

local NOW = 1800000000 -- fixed clock, start of a 60 s and of a 3600 s window
ngx.time = function()
    return NOW
end

local function conf(over)
    local c = { name = "api", read_count = 3, write_count = 2, window = 60, redis_host = "valkey", redis_port = 6379,
        redis_password_env = "EW_TEST_NO_SUCH_ENV", redis_timeout = 200, allow_degradation = true }
    for k, v in pairs(over or {}) do
        c[k] = v
    end
    return c
end

-- call runs the access phase for one request and returns status, body.
local function call(c, method, uri, sub, extra)
    local headers = { Authorization = sub and T.jwt({ sub = sub, azp = "eduworld-game-backend" }) or nil }
    for k, v in pairs(extra or {}) do
        headers[k] = v
    end
    core.reset(method, headers)
    ngx.var = { uri = uri, remote_addr = (extra and extra.ip) or "203.0.113.7" }
    return plugin.access(c, {})
end

T.test("ew-api-rate: rendered profiles pass the plugin schema; bad name or segment refused", function()
    T.ok(plugin.check_schema(conf({ name = "school_import", window = 3600, key_uri_segment = 4 })), "school_import profile")
    T.ok(plugin.check_schema(conf({ name = "media_presign" })), "media_presign profile")
    if core.schema_engine ~= "none" then
        T.ok(not plugin.check_schema(conf({ name = "api:x" })), "profile name with ':' must be refused (key injection)")
        T.ok(not plugin.check_schema(conf({ key_uri_segment = 0 })), "segment 0 refused")
    end
end)

T.test("ew-api-rate: reads and writes counted apart per user, 429 Problem Details with Retry-After", function()
    redis.reset()
    local c = conf()
    for i = 1, 3 do
        T.eq(call(c, "GET", "/api/v1/game/profile", "u-read"), nil, "read " .. i)
    end
    T.eq(core.response_headers()["RateLimit-Remaining"], "0", "remaining after 3 reads")
    for i = 1, 2 do
        T.eq(call(c, "POST", "/api/v1/game/profile", "u-read"), nil, "write " .. i .. " has its own counter")
    end
    local status, body = call(c, "GET", "/api/v1/game/profile", "u-read")
    T.eq(status, 429, "4th read")
    T.eq(body.code, "RATE_LIMITED", "code")
    T.eq(body.status, 429, "problem status")
    T.eq(body.retryable, true, "retryable")
    local h = core.response_headers()
    T.eq(h["Content-Type"], "application/problem+json", "content type")
    T.eq(h["RateLimit-Limit"], "3", "limit header")
    T.eq(h["Retry-After"], "60", "retry after = rest of the window")
    T.eq(call(c, "POST", "/api/v1/game/profile", "u-read"), 429, "3rd write")
end)

T.test("ew-api-rate: each profile has its own counter, keyed by sub and profile (never by IP)", function()
    redis.reset()
    local api, tele = conf({ name = "api", write_count = 1 }), conf({ name = "telemetry", write_count = 1 })
    T.eq(call(api, "POST", "/api/v1/game/profile", "u1"), nil, "api write")
    T.eq(call(tele, "POST", "/api/v1/game/telemetry", "u1"), nil, "telemetry write: other profile")
    T.eq(call(tele, "POST", "/api/v1/game/telemetry", "u2", { ip = "203.0.113.7" }), nil, "other user, same school NAT IP")
    T.eq(call(tele, "POST", "/api/v1/game/telemetry", "u1", { ip = "198.51.100.9" }), 429, "same user from another IP")
    for key in pairs(redis.store) do
        T.ok(key:match("^ew:rl:api:u[12]:[a-z_]+:write:%d+$"), "key shape " .. key)
        T.ok(not key:find("203.0.113.7", 1, true) and not key:find("198.51.100.9", 1, true), "no IP in " .. key)
    end
end)

T.test("ew-api-rate: school_import counts per user and school per hour (key_uri_segment 4)", function()
    redis.reset()
    local c = conf({ name = "school_import", read_count = 2, write_count = 2, window = 3600, key_uri_segment = 4 })
    local s1 = "/api/v1/schools/0b0e5a52-6c1f-4f7e-9a51-1f2f3c4d5e6f/sis-imports"
    local s2 = "/api/v1/schools/7d9b1c2a-3e4f-4a5b-8c6d-0e1f2a3b4c5d/sis-imports"
    T.eq(call(c, "POST", s1, "admin"), nil, "school 1 #1")
    T.eq(call(c, "POST", s1, "admin"), nil, "school 1 #2")
    T.eq(call(c, "POST", s2, "admin"), nil, "school 2 has its own counter")
    local status = call(c, "POST", s1, "admin")
    T.eq(status, 429, "school 1 #3")
    T.eq(core.response_headers()["Retry-After"], "3600", "hour window")
    local key = "ew:rl:api:admin:school_import:0b0e5a52-6c1f-4f7e-9a51-1f2f3c4d5e6f:write:" .. math.floor(NOW / 3600)
    T.eq(redis.store[key], 3, "counter " .. key)
    T.eq(redis.ttl[key], 3601, "ttl = window + 1")
end)

T.test("ew-api-rate: chat_report counts reports per reporter per hour, apart from the other writes (SECURITY §14)", function()
    redis.reset()
    local report = conf({ name = "chat_report", read_count = 20, write_count = 20, window = 3600 })
    local api = conf({ name = "api", write_count = 60 })
    local path = "/api/v1/chat/reports"
    for i = 1, 20 do
        T.eq(call(report, "POST", path, "kid-1"), nil, "report " .. i)
    end
    local status, body = call(report, "POST", path, "kid-1")
    T.eq(status, 429, "21st report in the hour")
    T.eq(body.code, "RATE_LIMITED", "code")
    T.eq(body.retryable, true, "retryable: the client says try again later")
    local h = core.response_headers()
    T.eq(h["Content-Type"], "application/problem+json", "problem json")
    T.eq(h["Retry-After"], "3600", "rest of the hour")
    T.eq(h["RateLimit-Limit"], "20", "limit header")
    -- Another student behind the same school NAT IP still reports; the reporter's other writes are not blocked.
    T.eq(call(report, "POST", path, "kid-2", { ip = "203.0.113.7" }), nil, "other reporter")
    T.eq(call(api, "POST", "/api/v1/chat/channels/x/messages", "kid-1"), nil, "api profile has its own counter")
    local key = "ew:rl:api:kid-1:chat_report:write:" .. math.floor(NOW / 3600)
    T.eq(redis.store[key], 21, "counter " .. key)
    T.eq(redis.ttl[key], 3601, "ttl = window + 1")
    -- Valkey down: the report goes through (a safety report is never refused because the counter is unavailable).
    redis.down = true
    T.eq(call(report, "POST", path, "kid-1"), nil, "allow_degradation")
    redis.down = false
end)

T.test("ew-api-rate: a crafted path segment shares one bucket", function()
    redis.reset()
    local c = conf({ name = "school_import", write_count = 1, window = 3600, key_uri_segment = 4 })
    T.eq(call(c, "POST", "/api/v1/schools/" .. string.rep("a", 65) .. "/sis-imports", "admin"), nil, "first crafted")
    T.eq(call(c, "POST", "/api/v1/schools/a:b*c/sis-imports", "admin"), 429, "second crafted shares the _ bucket")
    for key in pairs(redis.store) do
        T.ok(key:find(":school_import:_:", 1, true), "bucket _ in " .. key)
    end
end)

T.test("ew-api-rate: the window resets the counter", function()
    redis.reset()
    local c = conf({ write_count = 1 })
    T.eq(call(c, "POST", "/api/v1/game/profile", "u-win"), nil, "first")
    T.eq(call(c, "POST", "/api/v1/game/profile", "u-win"), 429, "second in the same minute")
    NOW = NOW + 60
    T.eq(call(c, "POST", "/api/v1/game/profile", "u-win"), nil, "next minute")
    NOW = NOW - 60
end)

T.test("ew-api-rate: Valkey down lets the request through, warns without the token", function()
    redis.reset()
    redis.down = true
    core.log_lines = {}
    local c = conf()
    T.eq(call(c, "POST", "/api/v1/game/profile", "u-down"), nil, "allow_degradation")
    T.ok(#core.log_lines == 1 and core.log_lines[1]:find("valkey unavailable", 1, true), "one warning")
    T.ok(not core.log_lines[1]:find("Bearer", 1, true), "token not logged")
    local status = call(conf({ allow_degradation = false }), "POST", "/api/v1/game/profile", "u-down")
    T.eq(status, 503, "no degradation")
    redis.down = false
end)

T.test("ew-api-rate: no bearer subject → not counted (openid-connect rejects before)", function()
    redis.reset()
    T.eq(call(conf(), "GET", "/api/v1/game/profile", nil), nil, "no token")
    T.eq(next(redis.store), nil, "nothing counted")
end)

T.test("ew-api-rate: never touches response cookies (Set-Cookie passes through)", function()
    T.eq(plugin.header_filter, nil, "no header_filter phase")
    T.eq(plugin.body_filter, nil, "no body_filter phase")
end)
