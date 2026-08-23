#!/usr/bin/env bash
set -euo pipefail

readonly CONTAINER_NAME="chat_rabbitmq"
readonly IMAGE="rabbitmq:3.13-management"

container_exists() {
    docker inspect "$CONTAINER_NAME" >/dev/null 2>&1
}

container_running() {
    [[ "$(docker inspect -f '{{.State.Running}}' "$CONTAINER_NAME" 2>/dev/null || true)" == "true" ]]
}

start_rabbitmq() {
    if container_running; then
        echo "RabbitMQ is already running."
    elif container_exists; then
        echo "Starting RabbitMQ..."
        docker start "$CONTAINER_NAME" >/dev/null
    else
        echo "Creating RabbitMQ..."
        docker run -d \
            --name "$CONTAINER_NAME" \
            -p 5672:5672 \
            -p 15672:15672 \
            "$IMAGE" >/dev/null
    fi
}

stop_rabbitmq() {
    if container_running; then
        echo "Stopping RabbitMQ..."
        docker stop "$CONTAINER_NAME" >/dev/null
    else
        echo "RabbitMQ is not running."
    fi
}

case "${1:-}" in
    start|up)
        start_rabbitmq
        ;;
    stop|down)
        stop_rabbitmq
        ;;
    logs)
        container_exists || { echo "RabbitMQ container does not exist." >&2; exit 1; }
        exec docker logs --tail 100 -f "$CONTAINER_NAME"
        ;;
    status)
        if container_running; then
            echo "RabbitMQ: running (management UI: http://localhost:15672)"
        elif container_exists; then
            echo "RabbitMQ: stopped"
        else
            echo "RabbitMQ: not created"
        fi
        ;;
    *)
        echo "Usage: $0 {up|down|logs|status}" >&2
        exit 1
        ;;
esac
