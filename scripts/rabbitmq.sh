#!/usr/bin/env bash
set -euo pipefail

readonly CONTAINER_NAME="chat_rabbitmq"
readonly CONTAINER_HOSTNAME="chat-rabbitmq"
readonly DATA_VOLUME="chat_rabbitmq_data"
readonly IMAGE="rabbitmq:3.13-management"

container_exists() {
    docker inspect "$CONTAINER_NAME" >/dev/null 2>&1
}

container_running() {
    [[ "$(docker inspect -f '{{.State.Running}}' "$CONTAINER_NAME" 2>/dev/null || true)" == "true" ]]
}

container_uses_data_volume() {
    docker inspect -f '{{range .Mounts}}{{if eq .Name "chat_rabbitmq_data"}}yes{{end}}{{end}}' \
        "$CONTAINER_NAME" 2>/dev/null | grep -q '^yes$'
}

container_health() {
    docker inspect -f '{{if .State.Health}}{{.State.Health.Status}}{{else}}unknown{{end}}' \
        "$CONTAINER_NAME" 2>/dev/null || true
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
            --hostname "$CONTAINER_HOSTNAME" \
            --volume "$DATA_VOLUME:/var/lib/rabbitmq" \
            --health-cmd "gosu rabbitmq rabbitmq-diagnostics -q ping" \
            --health-interval 5s \
            --health-timeout 5s \
            --health-retries 12 \
            --health-start-period 10s \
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

reset_rabbitmq() {
    if [[ "${1:-}" != "--force" ]]; then
        if [[ ! -t 0 ]]; then
            echo "Reset is destructive; rerun with 'reset --force'." >&2
            exit 1
        fi

        printf 'Delete the local RabbitMQ container, topology, queues, and messages? [y/N] '
        read -r answer
        [[ "$answer" =~ ^[Yy]$ ]] || { echo "Reset cancelled."; return; }
    fi

    echo "Resetting local RabbitMQ state..."
    if container_exists; then
        docker rm -f "$CONTAINER_NAME" >/dev/null
    fi
    if docker volume inspect "$DATA_VOLUME" >/dev/null 2>&1; then
        docker volume rm "$DATA_VOLUME" >/dev/null
    fi
    start_rabbitmq
}

rabbitmq_status() {
    if container_running; then
        echo "RabbitMQ: running (health: $(container_health), management UI: http://localhost:15672)"
        if ! container_uses_data_volume; then
            echo "RabbitMQ storage: legacy container layer (run 'scripts/rabbitmq.sh reset' to migrate)"
        fi
    elif container_exists; then
        echo "RabbitMQ: stopped"
        if ! container_uses_data_volume; then
            echo "RabbitMQ storage: legacy container layer (run 'scripts/rabbitmq.sh reset' to migrate)"
        fi
    else
        echo "RabbitMQ: not created"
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
        rabbitmq_status
        ;;
    reset)
        reset_rabbitmq "${2:-}"
        ;;
    *)
        echo "Usage: $0 {up|down|logs|status|reset [--force]}" >&2
        exit 1
        ;;
esac
