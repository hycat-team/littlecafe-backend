local cjson = require "cjson.safe"
local jwt = require "resty.jwt"
local redis = require "resty.redis"

local _M = {}

local AUTH_STATE_PREFIX = "identity:auth_state:"
local INTERNAL_AUTH_STATE_PATH = "/_internal_auth_state/"

-- Route policy is generated from OpenAPI security by
-- contracts/cmd/gateway-policy. It lists only public/optional exceptions;
-- everything else inherits policy.default (required, fail closed).
local policy = { default = "required", operations = {} }
local policy_path = os.getenv("GATEWAY_POLICY_FILE") or "/etc/nginx/lua/policy_gen.json"
local policy_file = io.open(policy_path, "r")
if policy_file then
    local decoded = cjson.decode(policy_file:read("*a"))
    policy_file:close()
    if decoded and decoded.operations then
        policy = decoded
    end
end

local function route_mode(method, path)
    for _, operation in ipairs(policy.operations) do
        if operation.method == method then
            local from, _, err = ngx.re.find(path, operation.pattern, "jo")
            if err then
                ngx.log(ngx.ERR, "invalid gateway policy regex: ", err)
            elseif from then
                return operation.mode
            end
        end
    end
    return policy.default or "required"
end

local function clear_identity_headers()
    ngx.req.clear_header("X-User-Id")
    ngx.req.clear_header("X-User-Roles")
    ngx.req.clear_header("X-User-Token")
    ngx.req.clear_header("X-Gateway-Auth")
end

local function extract_token()
    local headers = ngx.req.get_headers()
    local authorization = headers["authorization"]
    if authorization and authorization ~= "" then
        local scheme, token = string.match(authorization, "^(%S+)%s+(.+)$")
        if not scheme or string.lower(scheme) ~= "bearer" or token == "" then
            return nil, true
        end
        return token, true
    end
    local cookie = ngx.var.cookie_access_token
    if cookie and cookie ~= "" then
        return cookie, true
    end
    return nil, false
end

local function load_public_key()
    local path = os.getenv("JWT_PUBLIC_KEY_FILE")
    if not path or path == "" then
        return nil
    end
    local file = io.open(path, "r")
    if not file then
        return nil
    end
    local pem = file:read("*a")
    file:close()
    return pem
end

local public_key = load_public_key()

local function valid_roles(roles)
    if type(roles) ~= "table" or #roles == 0 then
        return false
    end
    for _, claim in ipairs(roles) do
        local role = claim.role
        if role == "STAFF" or role == "MANAGER" then
            if type(claim.branchId) ~= "string" or claim.branchId == "" then
                return false
            end
        elseif role == "GUARDIAN" or role == "ADMIN" then
            if claim.branchId ~= nil and claim.branchId ~= cjson.null then
                return false
            end
        else
            return false
        end
    end
    return true
end

local function verify_token(token)
    if not public_key then
        return nil, "missing_public_key"
    end
    local obj = jwt:load_jwt(token)
    if not obj or not obj.header or obj.header.alg ~= "ES256" then
        return nil, "algorithm"
    end
    local verified = jwt:verify_jwt_obj(public_key, obj)
    if not verified.verified then
        return nil, verified.reason or "signature"
    end
    local payload = verified.payload
    if payload.iss ~= (os.getenv("JWT_ISSUER") or "littlecafe") then
        return nil, "issuer"
    end
    local expected_aud = os.getenv("JWT_AUDIENCE") or "littlecafe-api"
    local audience_ok = false
    if type(payload.aud) == "table" then
        for _, audience in ipairs(payload.aud) do
            if audience == expected_aud then
                audience_ok = true
            end
        end
    elseif payload.aud == expected_aud then
        audience_ok = true
    end
    if not audience_ok then
        return nil, "audience"
    end
    if payload.type ~= "ACCESS_TOKEN" then
        return nil, "token_type"
    end
    if not payload.exp or tonumber(payload.exp) <= ngx.time() then
        return nil, "expired"
    end
    if not payload.sub or payload.sub == "" then
        return nil, "subject"
    end
    if not valid_roles(payload.roles) then
        return nil, "roles"
    end
    return payload
end

local function redis_get(account_id)
    local red = redis:new()
    red:set_timeouts(100, 100, 100)
    local ok, err = red:connect(os.getenv("REDIS_HOST") or "redis",
        tonumber(os.getenv("REDIS_PORT") or "6379"))
    if not ok then
        ngx.log(ngx.ERR, "auth state redis connect failed: ", err or "unknown")
        return nil, err
    end
    local password = os.getenv("REDIS_PASSWORD")
    if password and password ~= "" then
        local auth_ok, auth_err = red:auth(password)
        if not auth_ok then
            red:close()
            return nil, auth_err
        end
    end
    local db = tonumber(os.getenv("REDIS_DB") or "0")
    if db and db ~= 0 then
        red:select(db)
    end
    local value, get_err = red:get(AUTH_STATE_PREFIX .. account_id)
    red:set_keepalive(10000, 100)
    if get_err then
        ngx.log(ngx.ERR, "auth state redis get failed: ", get_err or "unknown")
        return nil, get_err
    end
    if value == ngx.null or not value or value == "" then
        return nil, nil
    end
    local decoded, decode_err = cjson.decode(value)
    if not decoded then
        ngx.log(ngx.ERR, "auth state redis decode failed: ", decode_err or "unknown")
        return nil, decode_err
    end
    return decoded
end

local function load_state(account_id)
    local state, err = redis_get(account_id)
    if state then
        return state
    end
    local res = ngx.location.capture(INTERNAL_AUTH_STATE_PATH .. account_id)
    if not res then
        return nil, "unavailable"
    end
    if res.status == 404 then
        return nil, "not_found"
    end
    if res.status ~= 200 then
        return nil, "unavailable"
    end
    local state = cjson.decode(res.body)
    if state and not state.ver then
        state.ver = state.version
    end
    return state
end

local function cors_headers()
    local origin = ngx.req.get_headers()["origin"]
    if not origin or origin == "" then
        return
    end
    local allowed = os.getenv("FRONTEND_ORIGINS") or ""
    for candidate in string.gmatch(allowed, "[^,]+") do
        if string.match(candidate, "^%s*(.-)%s*$") == origin then
            ngx.header["Access-Control-Allow-Origin"] = origin
            ngx.header["Access-Control-Allow-Credentials"] = "true"
            ngx.header["Vary"] = "Origin"
            ngx.header["Access-Control-Expose-Headers"] =
                "Content-Language, X-Trace-ID, WWW-Authenticate, RateLimit-Limit, RateLimit-Remaining, RateLimit-Reset, Retry-After, Deprecation, Sunset, Location"
            return
        end
    end
end

local function problem(status, title, detail, challenge)
    cors_headers()
    ngx.status = status
    ngx.header["Content-Type"] = "application/problem+json"
    ngx.header["X-Trace-ID"] = ngx.var.request_id or ""
    if challenge then
        ngx.header["WWW-Authenticate"] = challenge
    end
    local body = {
        type = "about:blank",
        title = title,
        status = status,
        detail = detail,
        instance = ngx.var.uri,
        traceId = ngx.var.request_id or "",
    }
    ngx.say(cjson.encode(body))
    return ngx.exit(status)
end

local function base64_roles(roles)
    return ngx.encode_base64(cjson.encode(roles))
end

function _M.access()
    clear_identity_headers()
    cors_headers()

    if ngx.req.get_method() == "OPTIONS" then
        ngx.status = ngx.HTTP_NO_CONTENT
        ngx.header["Access-Control-Allow-Methods"] = "GET,POST,PATCH,PUT,DELETE,OPTIONS"
        ngx.header["Access-Control-Allow-Headers"] =
            "Authorization,Content-Type,Accept,Accept-Language,Idempotency-Key,X-Trace-ID,Last-Event-ID"
        ngx.header["Access-Control-Max-Age"] = "600"
        return ngx.exit(ngx.HTTP_NO_CONTENT)
    end

    local path = ngx.var.uri
    local mode = route_mode(ngx.req.get_method(), path)
    if mode == "public" then
        return
    end

    local token, present = extract_token()
    if not present or token == nil then
        if mode == "optional" and not present then
            return
        end
        return problem(401, "Unauthorized", "Authentication required", "Bearer")
    end

    local claims, err = verify_token(token)
    if not claims then
        ngx.log(ngx.ERR, "gateway jwt rejected: ", err or "unknown")
        return problem(401, "Unauthorized", "Invalid access token", 'Bearer error="invalid_token"')
    end

    local ok, state, state_err = pcall(load_state, claims.sub)
    if not ok then
        ngx.log(ngx.ERR, "auth state lookup failed: ", state or state_err or "unknown")
        return problem(503, "Service Unavailable", "Authentication temporarily unavailable")
    end
    if not state then
        ngx.log(ngx.ERR, "auth state missing: ", state_err or "unknown", " subject=", claims.sub)
        if state_err == "not_found" then
            return problem(401, "Unauthorized", "Invalid access token", 'Bearer error="invalid_token"')
        end
        return problem(503, "Service Unavailable", "Authentication temporarily unavailable")
    end
    if tonumber(state.ver) ~= tonumber(claims.ver) then
        ngx.log(ngx.ERR, "auth state version mismatch token=", tostring(claims.ver), " redis=", tostring(state.ver), " subject=", claims.sub)
        return problem(401, "Unauthorized", "Invalid access token", 'Bearer error="invalid_token"')
    end
    if state.status ~= "ACTIVE" then
        cors_headers()
        return problem(403, "Forbidden", "Account is not active")
    end

    ngx.req.set_header("X-User-Id", claims.sub)
    ngx.req.set_header("X-User-Roles", base64_roles(claims.roles))
    ngx.req.set_header("X-User-Token", token)
    ngx.req.set_header("X-Gateway-Auth", os.getenv("GATEWAY_INTERNAL_TOKEN") or "")
end

return _M
