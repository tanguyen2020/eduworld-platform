-- Test double of apisix.core for the unit tests of the EduWorld plugins (deploy/apisix/tests/lua). Only the
-- functions the plugins call: schema check (APISIX's own apisix.core.schema when the image has it), request
-- headers/method/body of the fake request, response headers recorded per request, JSON (cjson) and a log that
-- keeps its lines so a test can assert what would be written.
local cjson = require("cjson.safe")

local _M = { log_lines = {} }

local req = { method = "GET", headers = {}, body = nil }
local resp = { headers = {} }

-- reset starts a new fake request: method, headers (case-insensitive) and raw body.
function _M.reset(method, headers, body)
    req.method = method or "GET"
    req.headers = {}
    for k, v in pairs(headers or {}) do
        req.headers[string.lower(k)] = v
    end
    req.body = body
    resp.headers = {}
end

function _M.response_headers()
    return resp.headers
end

local ok_schema, real_schema = pcall(require, "apisix.core.schema")
_M.schema = {
    check = function(schema, conf)
        if ok_schema and real_schema and real_schema.check then
            return real_schema.check(schema, conf)
        end
        return true
    end,
}
_M.schema_engine = ok_schema and "apisix.core.schema" or "none"

_M.request = {
    header = function(_, name)
        return req.headers[string.lower(name)]
    end,
    get_method = function()
        return req.method
    end,
    get_body = function(max, _)
        if req.body and max and #req.body > max then
            return nil, "request size " .. #req.body .. " is greater than the maximum size " .. max .. " allowed"
        end
        return req.body
    end,
}

_M.response = {
    set_header = function(...)
        local args = { ... }
        for i = 1, #args, 2 do
            resp.headers[args[i]] = args[i + 1]
        end
    end,
}

_M.json = {
    decode = function(s)
        return cjson.decode(s)
    end,
    encode = function(v)
        return cjson.encode(v)
    end,
}

local function logger(level)
    return function(...)
        local parts = {}
        for i = 1, select("#", ...) do
            parts[#parts + 1] = tostring(select(i, ...))
        end
        _M.log_lines[#_M.log_lines + 1] = level .. ": " .. table.concat(parts)
    end
end
_M.log = { warn = logger("warn"), error = logger("error"), info = logger("info") }

return _M
