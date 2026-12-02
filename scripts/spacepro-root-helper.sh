#!/usr/bin/env bash
set -euo pipefail

# Read-only bootloader lock / GKI / AVB inspection and safe unlocked fastboot helper
# for PICO Space Pro (B3110). Never exploits or bypasses locked bootloaders.

usage() {
  cat <<'EOF'
Usage:
  spacepro-root-helper.sh check
  spacepro-root-helper.sh flash --method <magisk|kernelsu> --image <patched.img> [--vbmeta <vbmeta.img>] [--execute]

Subcommands:
  check   Inspect bootloader lock, verified boot state, active A/B slot, GKI version,
          and boot/init_boot/vbmeta partitions via ADB.
  flash   Verify the bootloader is ALREADY unlocked (`ro.boot.flash.locked=0`) and
          print (or with `--execute`, run) the slot-aware fastboot flash commands.
EOF
}

ADB_ARGS=()
if [[ -n "${ADB_SERIAL:-}" ]]; then
  ADB_ARGS=(-s "$ADB_SERIAL")
fi

require_cmd() {
  command -v "$1" >/dev/null 2>&1 || {
    echo "Missing required command: $1" >&2
    exit 1
  }
}

cmd_check() {
  require_cmd adb
  adb "${ADB_ARGS[@]}" get-state >/dev/null

  adb "${ADB_ARGS[@]}" shell '
    locked="$(getprop ro.boot.flash.locked)"
    vstate="$(getprop ro.boot.verifiedbootstate)"
    vbstate="$(getprop ro.boot.vbmeta.device_state)"
    oem_sup="$(getprop ro.oem_unlock_supported)"
    oem_allow="$(getprop sys.oem_unlock_allowed)"
    btype="$(getprop ro.build.type)"
    dbg="$(getprop ro.debuggable)"
    slot="$(getprop ro.boot.slot_suffix)"
    kver="$(uname -r)"
    selinux="$(getenforce 2>/dev/null || echo unknown)"

    echo "=== PICO Space Pro Boot & Root Readiness ==="
    echo "Kernel / GKI       : $kver ($(uname -m))"
    echo "Build / SELinux    : type=$btype debuggable=$dbg selinux=$selinux"
    echo "Active A/B Slot    : ${slot:-none}"
    echo "Bootloader Locked  : ${locked:-unknown} (0=unlocked, 1=locked)"
    echo "Verified Boot      : ${vstate:-unknown} | vbmeta.device_state=${vbstate:-unknown}"
    echo "OEM Unlock Flags   : ro.oem_unlock_supported=${oem_sup:-unset} sys.oem_unlock_allowed=${oem_allow:-unset}"
    echo "--- Boot/AVB Block Nodes ---"
    ls -la /dev/block/by-name/*boot* /dev/block/by-name/*vbmeta* 2>/dev/null || true
    echo "--- Verdict ---"
    if [ "$locked" = "0" ] && [ "$vstate" = "orange" ]; then
      echo "UNLOCKED: Eligible for standard user-authorized Magisk (init_boot) or KernelSU-Next GKI boot patching."
    else
      echo "LOCKED: Bootloader is locked (verifiedbootstate=${vstate:-unknown})."
      echo "Rooting is blocked unless OEM bootloader unlocking becomes officially available."
      echo "In the meantime, use rootless spacepro-sshd / tailcat from /data/local/tmp."
    fi
  '
}

cmd_flash() {
  require_cmd adb
  local method=""
  local image_path=""
  local vbmeta_path=""
  local execute=0

  while [[ $# -gt 0 ]]; do
    case "$1" in
      --method)
        method="${2:-}"
        shift 2
        ;;
      --image)
        image_path="${2:-}"
        shift 2
        ;;
      --vbmeta)
        vbmeta_path="${2:-}"
        shift 2
        ;;
      --execute)
        execute=1
        shift
        ;;
      -h|--help)
        usage
        exit 0
        ;;
      *)
        echo "Unknown option: $1" >&2
        usage >&2
        exit 2
        ;;
    esac
  done

  if [[ "$method" != "magisk" && "$method" != "kernelsu" ]]; then
    echo "Invalid --method '$method'; expected 'magisk' or 'kernelsu'." >&2
    exit 2
  fi
  if [[ -z "$image_path" || ! -f "$image_path" ]]; then
    echo "Patched image file not found: '${image_path:-unset}'" >&2
    exit 2
  fi
  if [[ -n "$vbmeta_path" && ! -f "$vbmeta_path" ]]; then
    echo "vbmeta image file not found: '$vbmeta_path'" >&2
    exit 2
  fi

  adb "${ADB_ARGS[@]}" get-state >/dev/null
  local locked vstate slot
  locked="$(adb "${ADB_ARGS[@]}" shell getprop ro.boot.flash.locked | tr -d '\r\n')"
  vstate="$(adb "${ADB_ARGS[@]}" shell getprop ro.boot.verifiedbootstate | tr -d '\r\n')"
  slot="$(adb "${ADB_ARGS[@]}" shell getprop ro.boot.slot_suffix | tr -d '\r\n')"

  if [[ "$locked" != "0" || "$vstate" != "orange" ]]; then
    echo "ABORT: Device bootloader is locked (flash.locked=$locked, verifiedbootstate=$vstate)." >&2
    echo "Do not attempt flashing a patched image on a locked bootloader." >&2
    exit 1
  fi

  local target_part="boot${slot}"
  if [[ "$method" == "magisk" ]]; then
    # Android 13+ GKI devices with dedicated init_boot put ramdisk/Magisk in init_boot.
    if adb "${ADB_ARGS[@]}" shell "test -e /dev/block/by-name/init_boot${slot}"; then
      target_part="init_boot${slot}"
    fi
  fi

  echo "Active slot    : ${slot:-_a}"
  echo "Target partition: $target_part"
  echo "Image path     : $image_path"
  echo ""
  echo "Fastboot plan:"
  echo "  adb reboot bootloader"
  echo "  fastboot flash $target_part \"$image_path\""
  if [[ -n "$vbmeta_path" ]]; then
    echo "  fastboot flash --disable-verity --disable-verification vbmeta${slot} \"$vbmeta_path\""
  fi
  echo "  fastboot reboot"

  if [[ "$execute" -eq 0 ]]; then
    echo ""
    echo "Dry-run only. Re-run with --execute after backing up stock boot/init_boot/vbmeta."
    return 0
  fi

  require_cmd fastboot
  adb "${ADB_ARGS[@]}" reboot bootloader
  fastboot wait-for-device
  fastboot flash "$target_part" "$image_path"
  if [[ -n "$vbmeta_path" ]]; then
    fastboot flash --disable-verity --disable-verification "vbmeta${slot}" "$vbmeta_path"
  fi
  fastboot reboot
}

main() {
  local subcmd="${1:-check}"
  case "$subcmd" in
    check)
      shift || true
      cmd_check "$@"
      ;;
    flash)
      shift
      cmd_flash "$@"
      ;;
    -h|--help)
      usage
      ;;
    *)
      echo "Unknown subcommand: $subcmd" >&2
      usage >&2
      exit 2
      ;;
  esac
}

main "$@"
