FROM openresty/openresty:alpine

# envsubst is not present in the official OpenResty alpine image.
RUN apk add --no-cache gettext ca-certificates

# Pin the maintained lua-resty-jwt fork: the original SkyLothar library does not
# verify ES256 in its verify path.
RUN apk add --no-cache git \
    && git clone --depth 1 --branch v0.3.0 https://github.com/cdbattags/lua-resty-jwt.git /tmp/lua-resty-jwt \
    && git clone --depth 1 https://github.com/jkeys089/lua-resty-hmac.git /tmp/lua-resty-hmac \
    && mkdir -p /usr/local/openresty/lualib/resty \
    && cp -R /tmp/lua-resty-jwt/lib/resty/. /usr/local/openresty/lualib/resty/ \
    && cp /tmp/lua-resty-hmac/lib/resty/hmac.lua /usr/local/openresty/lualib/resty/hmac.lua \
    && rm -rf /tmp/lua-resty-jwt /tmp/lua-resty-hmac \
    && apk del git

COPY deployments/openresty/lua/ /usr/local/openresty/lualib/
RUN mkdir -p /etc/nginx/lua \
    && cp /usr/local/openresty/lualib/policy_gen.json /etc/nginx/lua/policy_gen.json
COPY deployments/openresty/auth.conf /etc/nginx/auth.conf
COPY deployments/openresty/http.conf /etc/nginx/conf.d/00-http.conf
COPY deployments/openresty/main.conf /etc/nginx/conf.d/00-env.main
COPY deployments/openresty/entrypoint.sh /entrypoint.sh
RUN chmod +x /entrypoint.sh

ENTRYPOINT ["/entrypoint.sh"]
