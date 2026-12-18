#!/usr/bin/env bash
# Включает и выключает ВМ с k3s.
#   up    запускает ВМ, ждёт готовности k3s и печатает IP
#   down  останавливает ВМ
#   mode [regular|preemptible]  без аргумента печатает режим, с аргументом останавливает ВМ и переключает режим
# Нужны yc с ролями compute.editor на ВМ и vpc.publicAdmin на каталог, jq и ssh для up.
# VM_ID: ID ВМ. Если не задан, скрипт берёт переменную VM_ID окружения vm на GitHub через gh.
# SSH_KEY: ключ для up, по умолчанию ~/.ssh/shugraph-ci.
set -euo pipefail

VM_ID=${VM_ID:-$(gh variable get VM_ID --env vm)}
SSH_USER=shugraph
SSH_KEY=${SSH_KEY:-$HOME/.ssh/shugraph-ci}

vm() { yc compute instance get --id "$VM_ID" --format json; }
status() { vm | jq -r .status; }
current_mode() {
  vm | jq -er 'if .scheduling_policy.preemptible == true then "preemptible" else "regular" end'
}

# Во время сбоев облака yc может упасть, хотя операция прошла, поэтому ориентируемся на статус ВМ, а не на код возврата.
wait_status() {
  for _ in $(seq 60); do
    [[ $(status) == "$1" ]] && return
    sleep 5
  done
  echo "ВМ не перешла в $1 за 5 минут, статус: $(status)" >&2
  return 1
}

SSHD_WAIT=120
SSHD_CHECKS=5
MAX_REISSUES=7

start() {
  for _ in $(seq 12); do
    yc compute instance start --id "$VM_ID" --async > /dev/null && return
    [[ $(status) != STOPPED ]] && return
    sleep 5
  done
  echo "ВМ не запустилась за минуту, статус: $(status)" >&2
  return 1
}

stop() {
  yc compute instance stop --id "$VM_ID" --async > /dev/null || true
  wait_status STOPPED
}

address() { vm | jq -r '.network_interfaces[0].primary_v4_address.one_to_one_nat.address // empty'; }

address_is() {
  local ip
  ip=$(address)
  [[ $1 == empty && -z $ip ]] || [[ $1 == present && -n $ip ]]
}

wait_address() {
  local want=$1
  for _ in $(seq 30); do
    address_is "$want" && return 0
    sleep 2
  done
  echo "Публичный IP не стал $want за минуту" >&2
  return 1
}

retry_nat() {
  local op=$1 want=$2
  shift 2
  for _ in $(seq 12); do
    yc compute instance "$op" --id "$VM_ID" --network-interface-index 0 "$@" --async > /dev/null && return
    address_is "$want" && return 0
    sleep 5
  done
  echo "Операция $op не прошла за минуту" >&2
  return 1
}

reissue_nat() {
  if [[ -n $(address) ]]; then
    retry_nat remove-one-to-one-nat empty
    wait_address empty
  fi
  retry_nat add-one-to-one-nat present --nat-ip-version ipv4
  wait_address present
}

sshd_stable() {
  local ok=0 deadline=$((SECONDS + SSHD_WAIT))
  while (( SECONDS < deadline )); do
    if [[ -n $(ssh-keyscan -T 5 -t ed25519 "$1" 2> /dev/null) ]]; then
      (( ++ok == SSHD_CHECKS )) && return
    else
      ok=0
    fi
    sleep 1
  done
  return 1
}

wait_k3s() {
  local ip=$1 out rc
  local ssh=(timeout 30 ssh -i "$SSH_KEY" -o BatchMode=yes -o StrictHostKeyChecking=accept-new -o ConnectTimeout=10
    -o ServerAliveInterval=5 -o ServerAliveCountMax=2 "$SSH_USER@$ip")
  for _ in $(seq 30); do
    rc=0
    out=$("${ssh[@]}" 'sudo k3s kubectl wait --for=condition=Ready node --all --timeout=10s && sudo k3s kubectl get nodes' 2>&1) || rc=$?
    if (( rc == 0 )); then
      printf '%s\n' "$out"
      return 0
    fi
    (( rc == 124 )) && out="команда на ВМ не завершилась за 30 секунд"
    echo "$(date -u +%T) k3s на $ip не готов: ${out##*$'\n'}" >&2
    sleep 10
  done
  echo "k3s не стал Ready за 10 минут" >&2
  return 1
}

up() {
  case $(status) in
    STOPPING) wait_status STOPPED; start ;;
    STOPPED) start ;;
  esac
  wait_status RUNNING

  local ip reissue
  for reissue in $(seq 0 "$MAX_REISSUES"); do
    ip=$(address)
    if [[ -z $ip ]]; then
      reissue_nat
      ip=$(address)
    fi
    sshd_stable "$ip" && break
    if (( reissue == MAX_REISSUES )); then
      echo "SSH на ВМ недоступен после $MAX_REISSUES смен адреса, последний IP $ip" >&2
      return 1
    fi
    echo "$(date -u +%T) IP $ip недоступен: sshd не ответил $SSHD_CHECKS раз подряд за $SSHD_WAIT с, меняю NAT" >&2
    reissue_nat
  done

  wait_k3s "$ip"
  echo "IP: $ip"
  [[ -n ${GITHUB_STEP_SUMMARY:-} ]] && echo "IP ВМ: \`$ip\`" >> "$GITHUB_STEP_SUMMARY"
  [[ -n ${GITHUB_OUTPUT:-} ]] && echo "ip=$ip" >> "$GITHUB_OUTPUT"
  return 0
}

down() {
  case $(status) in
    STARTING) wait_status RUNNING; stop ;;
    RUNNING) stop ;;
    *) wait_status STOPPED ;;
  esac
}

wait_mode() {
  local want=$1
  for _ in $(seq 30); do
    [[ $(current_mode) == "$want" ]] && return 0
    sleep 2
  done
  echo "Режим ВМ не стал $want за минуту, текущий: $(current_mode)" >&2
  return 1
}

update_preemptible() {
  local want=$1 flag=$2
  for _ in $(seq 12); do
    yc compute instance update --id "$VM_ID" --preemptible="$flag" --async > /dev/null && return 0
    [[ $(current_mode) == "$want" ]] && return 0
    sleep 5
  done
  echo "Не удалось переключить режим ВМ на $want за минуту" >&2
  return 1
}

mode() {
  if (( $# == 0 )); then
    current_mode
    return
  fi
  if (( $# != 1 )); then
    usage
    return 1
  fi

  local want=$1 flag
  case $want in
    regular) flag=false ;;
    preemptible) flag=true ;;
    *) usage; return 1 ;;
  esac

  local current
  current=$(current_mode)
  if [[ $current == "$want" ]]; then
    echo "Режим ВМ уже $want"
    return 0
  fi

  down
  update_preemptible "$want" "$flag"
  wait_mode "$want"
  echo "Режим ВМ переключён на $want"
}

usage() {
  echo "usage: $0 up|down|mode [regular|preemptible]" >&2
}

case ${1:-} in
  up | down)
    (( $# == 1 )) || { usage; exit 1; }
    "$1"
    ;;
  mode)
    shift
    mode "$@"
    ;;
  *) usage; exit 1 ;;
esac
