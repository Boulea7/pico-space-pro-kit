#!/usr/bin/env bash
set -euo pipefail

# Read-only hardware, OS, display, audio, virtualization, and port probe for PICO Space Pro.
ADB_ARGS=()
if [[ -n "${ADB_SERIAL:-}" ]]; then
  ADB_ARGS=(-s "$ADB_SERIAL")
fi

echo "=== Device & Build ==="
adb "${ADB_ARGS[@]}" shell '
  echo "Model: $(getprop ro.product.model) | Product: $(getprop ro.pxr.product.name) | Board: $(getprop ro.product.board)"
  echo "Android: $(getprop ro.build.version.release) (SDK $(getprop ro.build.version.sdk)) | OS: $(getprop ro.build.display.id)"
  echo "Kernel: $(uname -a)"
  echo "Uptime: $(uptime)"
  echo "Hypervisor: $(getprop ro.boot.hypervisor.version) | Protected VM: $(getprop ro.boot.hypervisor.protected_vm.supported)"
  echo "Battery: level=$(cat /sys/class/power_supply/battery/capacity 2>/dev/null || echo n/a)%"
'

echo "=== Spatial Displays & HDR ==="
adb "${ADB_ARGS[@]}" shell '
  dumpsys display 2>/dev/null | awk "
    !found && /DisplayDeviceInfo\{/ {
      found=1
      if (match(\$0, /renderFrameRate [0-9.]+/)) print substr(\$0, RSTART, RLENGTH)
      if (match(\$0, /colorMode [0-9]+, supportedColorModes \[[0-9, ]+\]/)) print substr(\$0, RSTART, RLENGTH)
      if (match(\$0, /hdrCapabilities HdrCapabilities\{[^}]+\}/)) print substr(\$0, RSTART, RLENGTH)
      if (match(\$0, /hdrSdrRatio [0-9.]+/)) print substr(\$0, RSTART, RLENGTH)
      if (match(\$0, /physicalPixelDisplaySizeRatio=[0-9.]+/)) print substr(\$0, RSTART, RLENGTH)
    }
  " || true
  dumpsys SurfaceFlinger 2>/dev/null | awk "
    /Device supports wide color:|ColorMode::|Current color mode:/ { print }
    !active_done && /activeMode=/ { print; active_done=1 }
    /resolution=/ && seen[\$0]++ == 0 {
      if (match(\$0, /resolution=[0-9]+x[0-9]+/)) {
        res = substr(\$0, RSTART+11, RLENGTH-11)
        counts[res]++
      }
    }
    END {
      for (r in counts) printf \"DisplayModeGroup: %s (%d refresh steps)\n\", r, counts[r]
    }
  " || true
'

echo "=== Audio Routing & STREAM_MUSIC ==="
adb "${ADB_ARGS[@]}" shell '
  dumpsys audio 2>/dev/null | awk "
    /^- STREAM_MUSIC:/ { in_sec=1 }
    in_sec { print; if (/Volume Group:/) { in_sec=0 } }
  " || true
'

echo "=== PICO Connect & Rootless Listeners ==="
adb "${ADB_ARGS[@]}" shell '
  ps -A -o pid,uid,name | grep -E "picostreamassistant|ps_server|spacepro-sshd|tailcat" | grep -v grep || echo "none active"
'

echo "=== Android Virtualization Framework (AVF) ==="
adb "${ADB_ARGS[@]}" shell '
  /apex/com.android.virt/bin/vm info 2>&1 || true
  echo "--- Disabled Virtualization Packages ---"
  pm list packages -d 2>/dev/null | grep -iE "virtualization|terminal" || echo "none"
'

echo "=== Listening TCP Ports ==="
adb "${ADB_ARGS[@]}" shell '
  awk '\''NR>1 && $4=="0A" {
    split($2, a, ":");
    p = strtonum("0x" a[2]);
    if (p > 0) printf "LISTEN :%d\n", p;
  }'\'' /proc/net/tcp /proc/net/tcp6 2>/dev/null | sort -u || true
'
