-- Unit tests of the EduWorld APISIX plugins (F004 T044, T046), run by the OpenResty CLI of the gateway image so
-- ngx.*, cjson, resty.limit.count (shared dict ew-login-limit), resty.hmac and resty.string are the real ones;
-- apisix.core and resty.redis are test doubles (stubs/). No network, no Valkey, no Keycloak.
--   bash deploy/apisix/scripts/test-lua.sh
local T = { passed = 0, failed = 0, failures = {} }

function T.eq(got, want, what)
    if got ~= want then
        error(string.format("%s: got %s, want %s", what or "value", tostring(got), tostring(want)), 2)
    end
end

function T.ok(cond, what)
    if not cond then
        error(what or "assertion failed", 2)
    end
end

function T.test(name, fn)
    local ok, err = pcall(fn)
    if ok then
        T.passed = T.passed + 1
        print("ok   " .. name)
    else
        T.failed = T.failed + 1
        T.failures[#T.failures + 1] = name .. ": " .. tostring(err)
        print("FAIL " .. name .. ": " .. tostring(err))
    end
end

-- jwt returns an unsigned bearer token with the given claims (openid-connect has verified it before the plugin).
function T.jwt(claims)
    local enc = function(s)
        return (ngx.encode_base64(s):gsub("%+", "-"):gsub("/", "_"):gsub("=", ""))
    end
    return "Bearer " .. enc('{"alg":"RS256"}') .. "." .. enc(require("cjson").encode(claims)) .. ".sig"
end

rawset(_G, "T", T) -- shared with the test files (rawset: no write-guard warning)
local core = require("apisix.core")
print("schema engine: " .. core.schema_engine)

local dir = arg and arg[0] and arg[0]:match("^(.*)/[^/]+$") or "."
for _, f in ipairs({ "ew_api_rate_test.lua", "ew_login_key_test.lua" }) do
    dofile(dir .. "/" .. f)
end

print(string.format("lua: %d passed, %d failed", T.passed, T.failed))
if T.failed > 0 then
    os.exit(1)
end
