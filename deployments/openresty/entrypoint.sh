#!/bin/sh
set -eu

template_dir="/etc/nginx/templates"
output_dir="/etc/nginx/conf.d"

if [ -d "$template_dir" ]; then
    mkdir -p "$output_dir"
    for template in "$template_dir"/*.template; do
        [ -e "$template" ] || continue
        name="$(basename "$template" .template)"
        envsubst '${API_DOMAIN} ${HTTPS_PORT}' < "$template" > "$output_dir/$name"
    done
fi

openresty -t
exec openresty -g 'daemon off;'
