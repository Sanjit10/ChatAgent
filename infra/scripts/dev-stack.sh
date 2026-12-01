#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
SERVER_DIR="$ROOT_DIR/server"
RUN_DIR="$ROOT_DIR/.run"
BIN_DIR="$RUN_DIR/bin"
LOG_DIR="$RUN_DIR/logs"
PID_DIR="$RUN_DIR/pids"

SERVICES=(chat-api ws-gateway message-delivery)

die() {
    echo "Error: $*" >&2
    exit 1
}

run_go() {
    if command -v mise >/dev/null && mise which go >/dev/null 2>&1; then
        mise exec -- go "$@"
    else
        go "$@"
    fi
}

pid_file() {
    printf '%s/%s.pid' "$PID_DIR" "$1"
}

is_running() {
    local file
    file="$(pid_file "$1")"
    [[ -f "$file" ]] && kill -0 "$(<"$file")" 2>/dev/null
}

wait_for_rabbitmq() {
    echo "Waiting for RabbitMQ..."
    for _ in {1..30}; do
        if docker exec --user rabbitmq chat_rabbitmq rabbitmq-diagnostics -q ping >/dev/null 2>&1 \
            && docker exec --user rabbitmq chat_rabbitmq rabbitmq-diagnostics -q listeners 2>/dev/null \
                | grep -q 'port: 5672'; then
            return 0
        fi
        sleep 1
    done
    die "RabbitMQ did not become ready within 30 seconds"
}

start_service() {
    local service="$1"
    if is_running "$service"; then
        echo "$service is already running (PID $(<"$(pid_file "$service")"))."
        return
    fi

    rm -f "$(pid_file "$service")"
    echo "Starting $service..."
    (
        cd "$ROOT_DIR"
        nohup "$BIN_DIR/$service" >"$LOG_DIR/$service.log" 2>&1 &
        echo $! >"$(pid_file "$service")"
    )
}

stop_service() {
    local service="$1"
    local file pid
    file="$(pid_file "$service")"

    if ! is_running "$service"; then
        echo "$service is not running."
        rm -f "$file"
        return
    fi

    pid="$(<"$file")"
    echo "Stopping $service (PID $pid)..."
    kill "$pid"
    for _ in {1..10}; do
        kill -0 "$pid" 2>/dev/null || break
        sleep 0.5
    done
    if kill -0 "$pid" 2>/dev/null; then
        echo "$service did not stop gracefully; killing it."
        kill -KILL "$pid"
    fi
    rm -f "$file"
}

up() {
    command -v docker >/dev/null || die "docker is not installed"
    [[ -f "$ROOT_DIR/.env" ]] || die "$ROOT_DIR/.env is missing"

    mkdir -p "$BIN_DIR" "$LOG_DIR" "$PID_DIR"
    "$ROOT_DIR/infra/scripts/rabbitmq.sh" up
    wait_for_rabbitmq

    echo "Building Go commands..."
    for service in "${SERVICES[@]}"; do
        (cd "$SERVER_DIR" && run_go build -o "$BIN_DIR/$service" "./cmd/$service")
        start_service "$service"
    done

    sleep 1
    local failed=0
    for service in "${SERVICES[@]}"; do
        if ! is_running "$service"; then
            echo "$service exited during startup. See $LOG_DIR/$service.log" >&2
            failed=1
        fi
    done
    (( failed == 0 )) || die "one or more processes failed to start"

    echo "ChatAgent stack is up. Use '$0 logs' to follow logs."
}

down() {
    mkdir -p "$PID_DIR"
    for ((index=${#SERVICES[@]}-1; index>=0; index--)); do
        stop_service "${SERVICES[index]}"
    done
    "$ROOT_DIR/infra/scripts/rabbitmq.sh" down
}

status() {
    "$ROOT_DIR/infra/scripts/rabbitmq.sh" status
    for service in "${SERVICES[@]}"; do
        if is_running "$service"; then
            echo "$service: running (PID $(<"$(pid_file "$service")"))"
        else
            echo "$service: stopped"
        fi
    done
    echo "PostgreSQL: external (not managed)"
}

logs() {
    local service="${1:-all}"
    mkdir -p "$LOG_DIR"

    if [[ "$service" == "rabbitmq" ]]; then
        exec "$ROOT_DIR/infra/scripts/rabbitmq.sh" logs
    fi

    if [[ "$service" != "all" ]]; then
        [[ " ${SERVICES[*]} " == *" $service "* ]] || die "unknown process '$service'"
        touch "$LOG_DIR/$service.log"
        exec tail -n 100 -F "$LOG_DIR/$service.log"
    fi

    for name in "${SERVICES[@]}"; do
        touch "$LOG_DIR/$name.log"
    done
    docker logs --tail 100 -f chat_rabbitmq >"$LOG_DIR/rabbitmq.log" 2>&1 &
    local rabbit_logs_pid=$!
    trap 'kill "$rabbit_logs_pid" 2>/dev/null || true' EXIT INT TERM
    tail -n 100 -F "$LOG_DIR"/*.log
}

case "${1:-}" in
    up) up ;;
    down) down ;;
    restart) down; up ;;
    logs) logs "${2:-all}" ;;
    status) status ;;
    *)
        echo "Usage: $0 {up|down|restart|status|logs [all|rabbitmq|chat-api|ws-gateway|message-delivery]}" >&2
        exit 1
        ;;
esac
