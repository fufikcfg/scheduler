#!/usr/bin/env bash
# Создаёт и устанавливает systemd unit для scheduler (аналог win/service_install.bat).
#
# Использование:
#   daemon_install.sh [опции]
#
# Опции:
#   -n, --name NAME         имя службы (по умолчанию: scheduler)
#   -d, --dir DIR           рабочий каталог с бинарником и .env (по умолчанию: /opt/scheduler)
#   -b, --bin PATH          путь к бинарнику (по умолчанию: <dir>/scheduler)
#   -u, --user USER         системный пользователь (по умолчанию: scheduler; создаётся, если нет)
#   -g, --group GROUP       группа (по умолчанию: совпадает с пользователем)
#   -D, --description TEXT  Description в unit-файле (по умолчанию: "Task scheduler")
#   -r, --restart POLICY    Restart= в unit-файле (по умолчанию: on-failure)
#       --no-enable         не включать автозапуск службы
#       --no-start          не запускать службу после установки
#       --dry-run           только напечатать unit-файл, ничего не менять
#   -h, --help              эта справка
#
# Пример:
#   sudo ./scripts/linux/daemon_install.sh --name scheduler-dev --dir /opt/scheduler-dev --user scheduler

set -euo pipefail

NAME="scheduler"
DIR="/opt/scheduler"
BIN=""
USER_NAME="scheduler"
GROUP=""
DESCRIPTION="Task scheduler"
RESTART="on-failure"
ENABLE=1
START=1
DRY_RUN=0

usage() {
    cat <<'EOF'
Создаёт и устанавливает systemd unit для scheduler.

Использование:
  daemon_install.sh [опции]

Опции:
  -n, --name NAME         имя службы (по умолчанию: scheduler)
  -d, --dir DIR           рабочий каталог с бинарником и .env (по умолчанию: /opt/scheduler)
  -b, --bin PATH          путь к бинарнику (по умолчанию: <dir>/scheduler)
  -u, --user USER         системный пользователь (по умолчанию: scheduler; создаётся, если нет)
  -g, --group GROUP       группа (по умолчанию: совпадает с пользователем)
  -D, --description TEXT  Description в unit-файле (по умолчанию: "Task scheduler")
  -r, --restart POLICY    Restart= в unit-файле (по умолчанию: on-failure)
      --no-enable         не включать автозапуск службы
      --no-start          не запускать службу после установки
      --dry-run           только напечатать unit-файл, ничего не менять
  -h, --help              эта справка

Пример:
  sudo ./scripts/linux/daemon_install.sh --name scheduler-dev --dir /opt/scheduler-dev --user scheduler
EOF
}

while [[ $# -gt 0 ]]; do
    case "$1" in
        -n|--name)        NAME="$2"; shift 2 ;;
        -d|--dir)         DIR="$2"; shift 2 ;;
        -b|--bin)         BIN="$2"; shift 2 ;;
        -u|--user)        USER_NAME="$2"; shift 2 ;;
        -g|--group)       GROUP="$2"; shift 2 ;;
        -D|--description) DESCRIPTION="$2"; shift 2 ;;
        -r|--restart)     RESTART="$2"; shift 2 ;;
        --no-enable)      ENABLE=0; shift ;;
        --no-start)       START=0; shift ;;
        --dry-run)        DRY_RUN=1; shift ;;
        -h|--help)        usage; exit 0 ;;
        *) echo "unknown option: $1" >&2; usage >&2; exit 2 ;;
    esac
done

BIN="${BIN:-$DIR/scheduler}"
GROUP="${GROUP:-$USER_NAME}"
UNIT_PATH="/etc/systemd/system/${NAME}.service"

UNIT="[Unit]
Description=${DESCRIPTION}
After=network-online.target postgresql.service
Wants=network-online.target

[Service]
Type=simple
User=${USER_NAME}
Group=${GROUP}
WorkingDirectory=${DIR}
ExecStart=${BIN}
Restart=${RESTART}
RestartSec=5s
# Приложение само завершает задачи и закрывает БД за <= 35 с (см. ARCHITECTURE.md §6)
TimeoutStopSec=45s
KillSignal=SIGTERM

[Install]
WantedBy=multi-user.target
"

if [[ "$DRY_RUN" -eq 1 ]]; then
    echo "$UNIT"
    exit 0
fi

# Привилегированные команды прогоняем через sudo, если скрипт запущен не от root.
SUDO=""
if [[ "$EUID" -ne 0 ]]; then
    SUDO="sudo"
fi

if [[ ! -x "$BIN" ]]; then
    echo "binary not found or not executable: $BIN" >&2
    exit 1
fi

if ! id "$USER_NAME" &>/dev/null; then
    echo "creating system user: $USER_NAME"
    $SUDO useradd --system --home "$DIR" --shell /usr/sbin/nologin "$USER_NAME"
fi

echo "installing $UNIT_PATH"
$SUDO tee "$UNIT_PATH" > /dev/null <<< "$UNIT"

$SUDO chown -R "$USER_NAME:$GROUP" "$DIR"
if [[ -f "$DIR/.env" ]]; then
    $SUDO chmod 600 "$DIR/.env"
fi

$SUDO systemctl daemon-reload

if [[ "$ENABLE" -eq 1 && "$START" -eq 1 ]]; then
    $SUDO systemctl enable --now "$NAME"
elif [[ "$ENABLE" -eq 1 ]]; then
    $SUDO systemctl enable "$NAME"
elif [[ "$START" -eq 1 ]]; then
    $SUDO systemctl start "$NAME"
fi

echo "daemon install ok: $NAME"
systemctl status "$NAME" --no-pager || true
