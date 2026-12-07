-- In-memory test double of resty.redis for the ew-api-rate unit tests: INCR/EXPIRE on a shared table, AUTH
-- recorded, and a switch to make the connection fail (Valkey unavailable → allow_degradation).
local _M = { store = {}, ttl = {}, auth_calls = {}, down = false }

local mt = { __index = {} }

function _M.new()
    return setmetatable({}, mt)
end

function _M.reset()
    _M.store, _M.ttl, _M.auth_calls, _M.down = {}, {}, {}, false
end

function mt.__index.set_timeouts() end

function mt.__index.connect(_, host, port)
    if _M.down then
        return nil, "connection refused"
    end
    _M.last_target = host .. ":" .. tostring(port)
    return true
end

function mt.__index.auth(_, a, b)
    _M.auth_calls[#_M.auth_calls + 1] = { a, b }
    return true
end

function mt.__index.incr(_, key)
    _M.store[key] = (_M.store[key] or 0) + 1
    return _M.store[key]
end

function mt.__index.expire(_, key, ttl)
    _M.ttl[key] = ttl
    return 1
end

function mt.__index.set_keepalive()
    return true
end

return _M
