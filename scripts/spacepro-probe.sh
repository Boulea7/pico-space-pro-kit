#!/usr/bin/env bash
set -euo pipefail

# Read-only hardware, OS, display, virtualization, audio, and port probe for PICO Space Pro.
ADB_ARGS=()
if [[ -n "${ADB_SERIAL:-}" ]]; then
  ADB_ARGS=(-s "$ADB_SERIAL")
fi

echo "=== Device & Build ==="
adb "${ADB_ARGS[@]}" shell '
  echo "Model: $(getprop ro.product.model) | Product: $(getprop ro.pxr.product.name) | Board: $(getprop ro.product.board)"
  echo "Android: $(getprop ro.build.version.release) (SDK $(getprop ro.build.version.sdk)) | OS: $(getprop ro.build.display.id)"
  echo "Kernel: $(uname -a)"
  echo "Hypervisor: $(getprop ro.boot.hypervisor.version) | Protected VM: $(getprop ro.boot.hypervisor.protected_vm.supported)"
  echo "Battery: level=$(cat /sys/class/power_supply/battery/capacity 2>/dev/null || echo n/a)%"
'

echo "=== Spatial Displays ==="
adb "${ADB_ARGS[@]}" shell dumpsys display | grep -E 'DisplayDeviceInfo|renderFrameRate|supportedModes' | head -n 6 || true

echo "=== Android Virtualization Framework (AVF) ==="
adb "${ADB_ARGS[@]}" shell '/apex/com.android.virt/bin/vm info 2>&1 || true'

echo "=== Listening TCP Ports ==="
adb "${ADB_ARGS[@]}" shell '
  if ss -tln 2>/dev/null; then
    true
  else
    awk '\''NR>1 && $4=="0A" {
      split($2, a, ":");
      p = strtonum("0x" a[2]);
      if (p > 0) printf "LISTEN :%d\n", p;
    }'\'' /proc/net/tcp /proc/net/tcp6 2>/dev/null | sort -u || true
  fi
'
