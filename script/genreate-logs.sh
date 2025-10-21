#!/usr/bin/env bash

LOGFILE="${ACCESS_LOG_FILE:-/var/log/nginx/ilyes.exam.bonp.me.access.log}"

generate_log() {
    # Array of user agents
    user_agents=(
        "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/141.0.0.0 Safari/537.36"
        "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"
        "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Firefox/115.0"
        "Mozilla/5.0 (iPhone; CPU iPhone OS 16_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/16.0 Mobile/15E148 Safari/604.1"
        "Mozilla/5.0 (Linux; Android 13; SM-G991B) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/110.0.0.0 Mobile Safari/537.36"
    )

    # Array of endpoints
    endpoints=(
        "/components/ProductsPage.js"
        "/services/Routes.js"
        "/components/ProductDetailsPage.js"
        "/components/LoginPage.js"
        "/components/ProductItem.js"
        "/components/AddProductForm.js"
        "/components/DashboardPage.js"
        "/images/icon.png"
        "/components/RegisterPage.js"
        "/components/AccountPage.js"
        "/api/categories/?"
        "/app.webmanifest"
    )

    # Generate random IP
    ip="$((RANDOM%256)).$((RANDOM%256)).$((RANDOM%256)).$((RANDOM%256))"

    # Random user agent
    ua_idx=$((RANDOM % ${#user_agents[@]}))
    user_agent="${user_agents[$ua_idx]}"

    # Random endpoint
    ep_idx=$((RANDOM % ${#endpoints[@]}))
    endpoint="${endpoints[$ep_idx]}"

    # Generate log line
    echo "$ip - - [$(date '+%d/%b/%Y:%H:%M:%S %z')] \"GET $endpoint HTTP/1.1\" 200 $((RANDOM%9000+500)) \"-\" \"$user_agent\" \"$ip\" rt=0.00$((RANDOM%10)) uct=0.000 uht=0.00$((RANDOM%10)) urt=0.00$((RANDOM%10))" >> "$LOGFILE"
}

count=${1:-20}
for ((i=1; i<=count; i++)); do
    generate_log
done