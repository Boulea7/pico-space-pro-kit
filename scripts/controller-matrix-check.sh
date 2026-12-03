#!/usr/bin/env bash
#
# controller-matrix-check.sh — PICO Space Pro 手柄 / 追踪器只读兼容性检查
#
# 只读采集头显输入设备清单，解析 dumpsys input 的 Event Hub 标识符
# (bus / vendor / product / KeyLayoutFile) 与 getevent -lp 的按键/轴/力反馈
# 能力，匹配内置的 PlayStation / Xbox / Switch / PICO 已知 VID:PID 目录，
# 打印 Markdown 风格表格；可选 --json 输出。
#
# 本脚本不向设备写入任何内容：只调用 adb devices / getevent / dumpsys /
# find(keylayout 目录列举) 等只读命令。
#
# 用法:
#   ./scripts/controller-matrix-check.sh
#   ADB_SERIAL=127.0.0.1:15555 ./scripts/controller-matrix-check.sh
#   ./scripts/controller-matrix-check.sh --serial PB3110**** --json
#   ./scripts/controller-matrix-check.sh --verbose
#
# 环境变量:
#   ADB_SERIAL  指定 adb 目标序列号或 transport（等价 --serial）。
#               多 transport（USB + 无线环回 + LAN）在线时必须显式指定。
#
# 退出码:
#   0  采集完成（无论是否发现外部手柄）
#   1  adb 目标不可达
#   2  参数错误或存在多个 adb transport 且未指定 ADB_SERIAL
#  127 找不到 adb
#
# 证据基线: docs/CONTROLLER_COMPAT_MATRIX.md
# 已知 ID 来源: 头显 /system/usr/keylayout 实机文件清单（2026-12-04 复核）、
# Linux 内核 hid-playstation / xpad / hid-nintendo 上游 ID 表、
# docs/PLAYSTATION_AND_BEYOND_VISION.md。

set -euo pipefail

SERIAL="${ADB_SERIAL:-}"
JSON_OUT=0
VERBOSE=0

usage() {
  cat <<'EOF'
用法: controller-matrix-check.sh [--serial <adb-serial>] [--json] [--verbose] [-h]

  --serial, -s <id>  指定 adb 目标（覆盖环境变量 ADB_SERIAL）
  --json              输出 JSON（设备表 + 已知 ID/keylayout 覆盖表）
  --verbose           表格后追加原始 `getevent -lp` 输出
  -h, --help          显示本帮助

只读命令: adb devices / getevent -lp / dumpsys input / keylayout 目录列举。
不执行任何 install / settings put / 写文件 / 重启操作。
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --serial|-s)
      [[ $# -ge 2 ]] || { echo "error: $1 需要一个参数" >&2; exit 2; }
      SERIAL="$2"
      shift 2
      ;;
    --json)
      JSON_OUT=1
      shift
      ;;
    --verbose|-v)
      VERBOSE=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "error: 未知参数: $1" >&2
      usage >&2
      exit 2
      ;;
  esac
done

if ! command -v adb >/dev/null 2>&1; then
  echo "error: PATH 中找不到 adb（请安装 Android Platform-Tools）" >&2
  exit 127
fi

# ---------------------------------------------------------------------------
# 解析 adb 目标：未指定时，仅当恰好一个 device 状态 transport 才自动选择
# ---------------------------------------------------------------------------
if [[ -z "$SERIAL" ]]; then
  DEVICE_LIST="$(adb devices | awk 'NR>1 && $2=="device" {print $1}')"
  DEVICE_COUNT="$(printf '%s\n' "$DEVICE_LIST" | grep -c . || true)"
  if [[ "$DEVICE_COUNT" -eq 1 ]]; then
    SERIAL="$DEVICE_LIST"
  else
    echo "error: 当前有 ${DEVICE_COUNT} 个 adb transport 处于 device 状态，" >&2
    echo "       请用 ADB_SERIAL=<serial> 或 --serial <serial> 指定目标：" >&2
    printf '%s\n' "$DEVICE_LIST" | sed 's/^/         - /' >&2 || true
    exit 2
  fi
fi

ADB=(adb -s "$SERIAL")
if ! "${ADB[@]}" get-state >/dev/null 2>&1; then
  echo 'error: adb 目标不可达: '"$SERIAL" >&2
  echo '       先运行 `adb devices` 确认 transport 状态（device / unauthorized / offline）。' >&2
  exit 1
fi

GENERATED_AT="$(date -u +%Y-%m-%dT%H:%M:%SZ 2>/dev/null || date +%Y-%m-%dT%H:%M:%S)"

# ---------------------------------------------------------------------------
# 采集（全部只读；命令失败时降级为空，不中断）
# ---------------------------------------------------------------------------
DUMPSYS_INPUT="$("${ADB[@]}" shell dumpsys input 2>/dev/null || true)"
GETEVENT_LP="$("${ADB[@]}" shell getevent -lp 2>/dev/null || true)"
KL_RAW="$("${ADB[@]}" shell \
  'find /system/usr/keylayout /vendor/usr/keylayout /product/usr/keylayout -type f \( -iname "Vendor_054c_*" -o -iname "Vendor_045e_*" -o -iname "Vendor_057e_*" \) 2>/dev/null' \
  2>/dev/null || true)"

# ---------------------------------------------------------------------------
# 已知手柄 / 追踪器目录
# 字段: vid|pid|厂商|型号|说明
# ID 依据: 头显 keylayout 实机文件名（2026-12-04 复核）+ Linux 上游驱动 ID 表。
# 057e:2006/2007（Joy-Con 左右）本机无专用 kl，仍列入目录以便名称/ID 匹配。
# ---------------------------------------------------------------------------
KNOWN_CATALOG='
054c|0ce6|Sony|PS5 DualSense|蓝牙或 USB-C OTG；本机有 Vendor_054c_Product_0ce6.kl 与 _fallback
054c|0df2|Sony|PS5 DualSense Edge|蓝牙或 USB-C OTG；本机有 Vendor_054c_Product_0df2.kl 与 _fallback
054c|05c4|Sony|PS4 DualShock 4 v1 (CUH-ZCT1)|本机有 05c4.kl 及 Version_8000/8100/8111 变体
054c|09cc|Sony|PS4 DualShock 4 v2 (CUH-ZCT2)|本机有 09cc.kl 及 Version_8000/8100/8111 变体
054c|0ba0|Sony|PS4 DualShock 4 USB 无线接收器|本机有 0ba0.kl 及 Version_8111
054c|0268|Sony|PS3 DualShock 3|本机有 0268.kl 及 Version_8000/8100/8111 变体
045e|0b12|Microsoft|Xbox Series X/S 控制器（USB profile）|本机有 Vendor_045e_Product_0b12.kl
045e|02ea|Microsoft|Xbox One S 控制器（蓝牙 profile）|本机有 02ea.kl
045e|02fd|Microsoft|Xbox One S 控制器（新固件蓝牙 profile）|本机有 02fd.kl
045e|02dd|Microsoft|Xbox One 控制器（固件 profile）|本机有 02dd.kl
045e|02d1|Microsoft|Xbox One 控制器（有线/早期 profile）|本机有 02d1.kl
045e|02e3|Microsoft|Xbox One Elite 控制器|本机有 02e3.kl
045e|02e0|Microsoft|Xbox 系列 profile（型号待连接实测确认）|本机有 02e0.kl
045e|02a1|Microsoft|Xbox 系列 profile（型号待连接实测确认）|本机有 02a1.kl
045e|028e|Microsoft|Xbox 360 控制器（有线）|本机有 028e.kl
045e|028f|Microsoft|Xbox 360 无线接收器|本机有 028f.kl
057e|2009|Nintendo|Switch Pro Controller|蓝牙或 USB；本机有 Vendor_057e_Product_2009.kl
057e|2006|Nintendo|Switch Joy-Con（左）|本机无专用 kl；通常与右柄各为一个 HID 节点，待实测
057e|2007|Nintendo|Switch Joy-Con（右）|本机无专用 kl；通常与左柄各为一个 HID 节点，待实测
'

# 能力词表（getevent -lp 标签；按词边界匹配，避免 BTN_TL 误匹配 BTN_TL2）
CAP_TOKENS='BTN_GAMEPAD,BTN_SOUTH,BTN_EAST,BTN_WEST,BTN_NORTH,BTN_TL,BTN_TR,BTN_TL2,BTN_TR2,BTN_SELECT,BTN_START,BTN_MODE,BTN_THUMBL,BTN_THUMBR,BTN_TOUCH,BTN_TOOL_FINGER,KEY_BACK,KEY_MENU,KEY_HOMEPAGE,KEY_CAMERA,KEY_UP,KEY_DOWN,KEY_LEFT,KEY_RIGHT,ABS_X,ABS_Y,ABS_Z,ABS_RX,ABS_RY,ABS_RZ,ABS_HAT0X,ABS_HAT0Y,ABS_GAS,ABS_BRAKE,ABS_MT_POSITION_X,ABS_MT_POSITION_Y,ABS_MT_TRACKING_ID,FF_RUMBLE,FF_PERIODIC,FF_CONSTANT'

# ---------------------------------------------------------------------------
# 解析 dumpsys input 的 Event Hub 设备块（4 空格缩进的 "N: name" 头）
# 输出 TSV: path<TAB>name<TAB>classes<TAB>identifier<TAB>keylayout
# ---------------------------------------------------------------------------
EH_TSV="$(printf '%s\n' "$DUMPSYS_INPUT" | awk '
/^Event Hub State:/ { in_eh = 1; next }
/^Input Reader State/ { in_eh = 0 }
!in_eh { next }
/^    -?[0-9]+: / {
  if (name != "") {
    printf "%s\t%s\t%s\t%s\t%s\n", path, name, classes, ident, klfile
  }
  header = $0
  sub(/^    -?[0-9]+: /, "", header)
  name = header
  classes = ""; path = ""; ident = ""; klfile = ""
  next
}
/^      Classes: / { sub(/^      Classes: /, ""); classes = $0; next }
/^      Path: /     { sub(/^      Path: /, ""); path = $0; next }
/^      Identifier: / { sub(/^      Identifier: /, ""); ident = $0; next }
/^      KeyLayoutFile: / { sub(/^      KeyLayoutFile: /, ""); klfile = $0; next }
END {
  if (name != "") {
    printf "%s\t%s\t%s\t%s\t%s\n", path, name, classes, ident, klfile
  }
}
')"

# 解析 getevent -lp 块
# 输出 TSV: node<TAB>name<TAB>caps(逗号分隔)
GE_TSV="$(printf '%s\n' "$GETEVENT_LP" | awk -v TOKS="$CAP_TOKENS" '
BEGIN {
  ntok = split(TOKS, tok, ",")
}
/^add device / {
  if (node != "") {
    printf "%s\t%s\t%s\n", node, gname, caps
  }
  node = $0
  sub(/^add device [0-9]+: /, "", node)
  gname = ""; caps = ""
  for (i = 1; i <= ntok; i++) seen[i] = 0
  next
}
/^  name:/ {
  gname = $0
  sub(/^  name:[[:space:]]*/, "", gname)
  gsub(/^"|"$/, "", gname)
  next
}
{
  for (i = 1; i <= ntok; i++) {
    if (seen[i]) continue
    t = tok[i]
    if ($0 ~ ("(^|[^A-Z0-9_])" t "([^A-Z0-9_]|$)")) {
      seen[i] = 1
      if (caps == "") caps = t; else caps = caps "," t
    }
  }
}
END {
  if (node != "") {
    printf "%s\t%s\t%s\n", node, gname, caps
  }
}
')"

# keylayout 原始清单供 kl_files_for 按 VID:PID 检索（不做全局归一）

kl_files_for() {
  # $1=vid(4hex) $2=pid(4hex) -> 匹配的 kl 文件名（basename，空格连接）
  local vid pid
  vid="$(printf '%s' "$1" | tr 'a-f' 'A-F')"
  pid="$(printf '%s' "$2" | tr 'a-f' 'A-F')"
  printf '%s\n' "$KL_RAW" \
    | grep -iE "Vendor_${vid}_Product_${pid}(_|\\.kl)" 2>/dev/null \
    | awk -F/ '{print $NF}' | sort -u | tr '\n' ' ' | sed 's/ $//' || true
}

norm_hex4() {
  local h="$1"
  h="${h#0x}"
  h="${h#0X}"
  if [[ "$h" =~ ^[0-9A-Fa-f]+$ ]]; then
    printf '%04x' "$((16#$h))"
  else
    printf '%s' "$h" | tr 'A-F' 'a-f'
  fi
}

bus_name() {
  case "$1" in
    0000) echo "unknown/virtual" ;;
    0001) echo "PCI" ;;
    0003) echo "USB" ;;
    0005) echo "Bluetooth" ;;
    0006) echo "virtual" ;;
    0018) echo "I2C" ;;
    0019) echo "HOST(platform)" ;;
    001c) echo "SPI" ;;
    *) echo "bus=0x$1" ;;
  esac
}

# 按 VID:PID 查目录；命中则设置 M_FAMILY/M_MODEL/M_NOTE/MATCH_BY=id
catalog_by_id() {
  local vid="$1" pid="$2" f_vid f_pid
  M_FAMILY=""; M_MODEL=""; M_NOTE=""; MATCH_BY=""
  [[ -n "$vid" && -n "$pid" ]] || return 0
  while IFS='|' read -r f_vid f_pid M_FAMILY M_MODEL M_NOTE; do
    [[ -z "$f_vid" ]] && continue
    if [[ "$f_vid" == "$vid" && "$f_pid" == "$pid" ]]; then
      MATCH_BY="vid:pid"
      return 0
    fi
  done <<< "$KNOWN_CATALOG"
}

# 按设备名兜底匹配（虚拟节点 / 标识符全零 / 名称含厂商串）
catalog_by_name() {
  local n="$1"
  M_FAMILY=""; M_MODEL=""; M_NOTE=""; MATCH_BY=""
  case "$n" in
    *DualSense*Edge*)
      M_FAMILY="Sony"; M_MODEL="PS5 DualSense Edge"; MATCH_BY="name" ;;
    *DualSense*)
      M_FAMILY="Sony"; M_MODEL="PS5 DualSense"; MATCH_BY="name" ;;
    *DualShock*4*|*DUALSHOCK*4*)
      M_FAMILY="Sony"; M_MODEL="PS4 DualShock 4"; MATCH_BY="name" ;;
    *DualShock*3*|*DUALSHOCK*3*)
      M_FAMILY="Sony"; M_MODEL="PS3 DualShock 3"; MATCH_BY="name" ;;
    *Switch*Pro*|*"Pro Controller"*)
      M_FAMILY="Nintendo"; M_MODEL="Switch Pro Controller"; MATCH_BY="name" ;;
    *Joy-Con*|*JoyCon*)
      M_FAMILY="Nintendo"; M_MODEL="Switch Joy-Con（左右节点需按名称/ID 区分）"; MATCH_BY="name" ;;
    *Xbox*)
      M_FAMILY="Microsoft"; M_MODEL="Xbox 系列控制器（PID 待核对）"; MATCH_BY="name" ;;
    *pico-virtual-input*|*pvr-virtual-input*|*PICO*Controller*)
      M_FAMILY="PICO"; M_MODEL="PICO 官方 6DoF 手柄虚拟输入节点"; MATCH_BY="name" ;;
    *Motion*Tracker*|*motion-tracker*)
      M_FAMILY="PICO"; M_MODEL="PICO Motion Tracker（预期不走标准 Input 节点）"; MATCH_BY="name" ;;
    *qcom-hv-haptics*)
      M_FAMILY="Qualcomm"; M_MODEL="高通触觉 HAL 节点（FF，非手柄）"; MATCH_BY="name" ;;
    *angle_sensor*|*pmic_*|*gpio-keys*)
      M_FAMILY="系统"; M_MODEL="机身按键/传感器节点（非外设手柄）"; MATCH_BY="name" ;;
    *)
      M_FAMILY=""; M_MODEL="未登记输入设备"; MATCH_BY="none" ;;
  esac
}

json_escape() {
  printf '%s' "$1" | sed -e 's/\\/\\\\/g' -e 's/"/\\"/g'
}

json_caps_array() {
  local caps="$1" first=1 c
  printf '['
  if [[ -n "$caps" ]]; then
    IFS=',' read -ra CAP_ARR <<< "$caps"
    for c in "${CAP_ARR[@]}"; do
      if [[ "$first" -eq 1 ]]; then printf '"%s"' "$(json_escape "$c")"; first=0
      else printf ',"%s"' "$(json_escape "$c")"; fi
    done
  fi
  printf ']'
}
# ---------------------------------------------------------------------------
# 汇总设备记录
# 记录字段用单元分隔符 \x1f 连接（不能用 TAB：read 的 IFS 空白会折叠空字段）:
# path US name US classes US bus US vid US pid US klfile US caps
# US match_by US family US model US note
# ---------------------------------------------------------------------------
REC_SEP=$'\x1f'
RECORDS=""
KNOWN_GAMEPAD_COUNT=0
PICO_NODE_COUNT=0
UNKNOWN_COUNT=0

while IFS=$'\t' read -r eh_path eh_name eh_classes eh_ident eh_kl; do
  [[ -z "${eh_name:-}" && -z "${eh_path:-}" ]] && continue

  # 从 Identifier 提取 bus/vendor/product
  raw_bus="$(printf '%s' "$eh_ident" | sed -n 's/.*bus=0x\([0-9A-Fa-f]*\).*/\1/p' || true)"
  raw_vid="$(printf '%s' "$eh_ident" | sed -n 's/.*vendor=0x\([0-9A-Fa-f]*\).*/\1/p' || true)"
  raw_pid="$(printf '%s' "$eh_ident" | sed -n 's/.*product=0x\([0-9A-Fa-f]*\).*/\1/p' || true)"
  bus4="$(norm_hex4 "${raw_bus:-0}")"
  vid4="$(norm_hex4 "${raw_vid:-0}")"
  pid4="$(norm_hex4 "${raw_pid:-0}")"
  # 全零标识符对实体外设无意义（虚拟/平台设备），匹配时不按 ID
  if [[ "$vid4" == "0000" && "$pid4" == "0000" ]]; then
    vid_match=""; pid_match=""
  else
    vid_match="$vid4"; pid_match="$pid4"
  fi

  # 关联 getevent 能力（按节点路径）
  ge_caps=""
  if [[ -n "$eh_path" && "$eh_path" != "<virtual>" ]]; then
    ge_line="$(printf '%s\n' "$GE_TSV" | awk -F'\t' -v p="$eh_path" '$1==p {print $3; exit}')"
    ge_caps="$ge_line"
  fi

  catalog_by_id "$vid_match" "$pid_match"
  if [[ "$MATCH_BY" != "vid:pid" ]]; then
    catalog_by_name "$eh_name"
  fi

  case "$MATCH_BY" in
    vid:pid)
      KNOWN_GAMEPAD_COUNT=$((KNOWN_GAMEPAD_COUNT + 1)) ;;
    name)
      case "$M_FAMILY" in
        Sony|Microsoft|Nintendo) KNOWN_GAMEPAD_COUNT=$((KNOWN_GAMEPAD_COUNT + 1)) ;;
      esac ;;
  esac
  if [[ "$M_FAMILY" == "PICO" ]]; then
    PICO_NODE_COUNT=$((PICO_NODE_COUNT + 1))
  fi
  if [[ "$MATCH_BY" == "none" ]]; then
    UNKNOWN_COUNT=$((UNKNOWN_COUNT + 1))
  fi

  RECORDS="${RECORDS}${eh_path}${REC_SEP}${eh_name}${REC_SEP}${eh_classes}${REC_SEP}${bus4}${REC_SEP}${vid4}${REC_SEP}${pid4}${REC_SEP}${eh_kl}${REC_SEP}${ge_caps}${REC_SEP}${MATCH_BY}${REC_SEP}${M_FAMILY}${REC_SEP}${M_MODEL}${REC_SEP}${M_NOTE}"$'\n'
done <<< "$EH_TSV"

# ---------------------------------------------------------------------------
# 输出
# ---------------------------------------------------------------------------
if [[ "$JSON_OUT" -eq 1 ]]; then
  DEV_JSON=""
  while IFS="$REC_SEP" read -r r_path r_name r_classes r_bus r_vid r_pid r_kl r_caps r_by r_family r_model r_note; do
    [[ -z "${r_name:-}" && -z "${r_path:-}" ]] && continue
    obj="{\"node\":\"$(json_escape "$r_path")\",\"name\":\"$(json_escape "$r_name")\","
    obj="${obj}\"android_classes\":\"$(json_escape "$r_classes")\",\"bus\":\"$(bus_name "$r_bus")\","
    obj="${obj}\"bus_id\":\"0x${r_bus}\",\"vendor_id\":\"0x${r_vid}\",\"product_id\":\"0x${r_pid}\","
    obj="${obj}\"keylayout\":\"$(json_escape "$r_kl")\",\"capabilities\":$(json_caps_array "$r_caps"),"
    obj="${obj}\"match_by\":\"$r_by\",\"family\":\"$(json_escape "$r_family")\",\"model\":\"$(json_escape "$r_model")\","
    obj="${obj}\"catalog_note\":\"$(json_escape "$r_note")\"}"
    if [[ -z "$DEV_JSON" ]]; then DEV_JSON="$obj"; else DEV_JSON="${DEV_JSON},${obj}"; fi
  done <<< "$RECORDS"

  CAT_JSON=""
  while IFS='|' read -r c_vid c_pid c_family c_model c_note; do
    [[ -z "$c_vid" ]] && continue
    kl_hits="$(kl_files_for "$c_vid" "$c_pid")"
    kl_present=0; [[ -n "$kl_hits" ]] && kl_present=1
    obj="{\"vendor_id\":\"$c_vid\",\"product_id\":\"$c_pid\",\"family\":\"$(json_escape "$c_family")\","
    obj="${obj}\"model\":\"$(json_escape "$c_model")\",\"keylayout_present\":$kl_present,"
    obj="${obj}\"keylayout_files\":\"$(json_escape "$kl_hits")\",\"note\":\"$(json_escape "$c_note")\"}"
    if [[ -z "$CAT_JSON" ]]; then CAT_JSON="$obj"; else CAT_JSON="${CAT_JSON},${obj}"; fi
  done <<< "$KNOWN_CATALOG"

  printf '{\n'
  printf '  "tool": "scripts/controller-matrix-check.sh",\n'
  printf '  "generated_at": "%s",\n' "$GENERATED_AT"
  printf '  "target_adb_serial": "%s",\n' "$(json_escape "$SERIAL")"
  printf '  "read_only": true,\n'
  printf '  "device_count": %d,\n' "$(printf '%s\n' "$RECORDS" | grep -c . || true)"
  printf '  "known_console_gamepad_nodes": %d,\n' "$KNOWN_GAMEPAD_COUNT"
  printf '  "pico_official_nodes": %d,\n' "$PICO_NODE_COUNT"
  printf '  "devices": [%s],\n' "$DEV_JSON"
  printf '  "known_catalog_keylayout": [%s]\n' "$CAT_JSON"
  printf '}\n'
  exit 0
fi

# ---------------- 人类可读表格 ----------------
echo "=============================================================================="
echo " PICO Space Pro 手柄 / 追踪器只读兼容性检查"
echo " 目标 ADB transport : $SERIAL"
echo " 采集时间 (UTC)     : $GENERATED_AT"
echo " 数据来源           : dumpsys input (Event Hub) + getevent -lp + keylayout 清单"
echo " 只读声明           : 未向设备执行任何写操作"
echo "=============================================================================="
echo
echo "[1] Android InputReader / EventHub 输入设备（按 /dev/input 节点）"
echo
printf '| %-14s | %-34s | %-22s | %-11s | %-13s | %-26s | %s |\n' \
  "节点" "名称" "Android Classes" "Bus" "VID:PID" "目录匹配" "能力摘要(摘)"
echo "|----------------|------------------------------------|------------------------|-------------|---------------|----------------------------|------------------------------------------------|"
while IFS="$REC_SEP" read -r r_path r_name r_classes r_bus r_vid r_pid r_kl r_caps r_by r_family r_model r_note; do
  [[ -z "${r_name:-}" && -z "${r_path:-}" ]] && continue
  node_disp="${r_path##*/}"; [[ -z "$node_disp" ]] && node_disp="$r_path"
  id_disp="${r_vid}:${r_pid}"
  match_disp="$r_model"
  [[ "$r_by" == "vid:pid" ]] && match_disp="${r_family} / ${r_model} [ID]"
  [[ "$r_by" == "name" ]] && match_disp="${r_model} [名称]"
  [[ "$r_by" == "none" ]] && match_disp="$r_model"
  # 能力列过长时保留前 12 个词
  caps_disp="$r_caps"
  cap_count="$(printf '%s' "$caps_disp" | tr ',' '\n' | grep -c . || true)"
  if [[ "$cap_count" -gt 12 ]]; then
    caps_disp="$(printf '%s' "$caps_disp" | tr ',' '\n' | head -12 | tr '\n' ',' | sed 's/,$/…/')"
  fi
  printf '| %-14s | %-34s | %-22s | %-11s | %-13s | %-26s | %s |\n' \
    "$node_disp" "$r_name" "$r_classes" "$(bus_name "$r_bus")" "$id_disp" "$match_disp" "$caps_disp"
done <<< "$RECORDS"
echo
echo '    KeyLayout 解析（dumpsys KeyLayoutFile）与完整能力见 `dumpsys input` / `getevent -lp`。'
echo "    注意：量产 user 固件上 shell 无权读取 /proc/bus/input/devices 与 /sys/class/input/*/id/*，"
echo "    本脚本改用 dumpsys input 的 Identifier 字段获取 VID:PID（2026-12-04 真机复核）。"
echo

echo "[2] 已知主机手柄 ID 目录 × 本机 keylayout 覆盖"
echo
printf '| %-9s | %-11s | %-38s | %-10s | %s |\n' "厂商" "VID:PID" "型号" "本机 kl" "说明"
echo "|-----------|-------------|------------------------------------------|------------|------|"
while IFS='|' read -r c_vid c_pid c_family c_model c_note; do
  [[ -z "$c_vid" ]] && continue
  kl_hits="$(kl_files_for "$c_vid" "$c_pid")"
  if [[ -n "$kl_hits" ]]; then kl_disp="有"; else kl_disp="无专用"; fi
  printf '| %-9s | %-11s | %-38s | %-10s | %s |\n' \
    "$c_family" "${c_vid}:${c_pid}" "$c_model" "$kl_disp" "$c_note"
done <<< "$KNOWN_CATALOG"
echo

echo "[3] 判定摘要"
echo "    - 匹配到的已知主机手柄节点 : ${KNOWN_GAMEPAD_COUNT}"
echo "    - PICO 官方虚拟输入节点     : ${PICO_NODE_COUNT}（pico/pvr-virtual-input）"
echo "    - 未登记输入设备节点        : ${UNKNOWN_COUNT}"
if [[ "$KNOWN_GAMEPAD_COUNT" -eq 0 ]]; then
  echo "    - 当前未发现已连接的 PlayStation / Xbox / Switch 主机手柄。"
  echo "      请先在头显 设置 → 蓝牙 配对，或用 USB-C OTG 直连手柄后重跑本脚本。"
fi
echo

echo "[4] 建议的下一步只读验证（把 <eventN> 换成上表节点）"
echo "    adb -s ${SERIAL} shell getevent -lp                 # 全部设备按键/轴/FF 能力"
echo "    adb -s ${SERIAL} shell getevent -lt /dev/input/eventN   # 逐键实时事件（带时间戳）"
echo "    adb -s ${SERIAL} shell dumpsys input                # InputReader 分类与 KeyLayout"
echo "    ./scripts/install-gaming-apks.sh --list             # 内核 HID/keylayout/UVC 审计"
echo "    spacepro gaming audit                               # kit CLI 等价审计（主仓 v0.3.0+）"
echo
echo "    归档实测输出时请脱敏：设备序列号写作 PB3110****，不记录蓝牙 MAC、私网 IP、SSID。"

if [[ "$VERBOSE" -eq 1 ]]; then
  echo
  echo "=============================================================================="
  echo " 原始 getevent -lp 输出"
  echo "=============================================================================="
  printf '%s\n' "$GETEVENT_LP"
fi

exit 0
