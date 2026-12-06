#!/bin/bash
# Agranda el sistema de archivos montado en un punto para que ocupe su disco.
set -eu
PUNTO="{punto}"
ORIGEN="$(findmnt -no SOURCE "$PUNTO" || true)"
if [ -z "$ORIGEN" ]; then
  echo "no hay nada montado en $PUNTO"
  lsblk -f
  exit 1
fi
TIPO="$(findmnt -no FSTYPE "$PUNTO")"
PADRE="$(lsblk -no PKNAME "$ORIGEN" | head -1)"
if [ -n "$PADRE" ]; then
  # Es una partición: primero crece ella. growpart sale con 1 si ya ocupa todo.
  growpart "/dev/$PADRE" "$(echo "$ORIGEN" | grep -o '[0-9]*$')" || true
fi
case "$TIPO" in
  xfs) xfs_growfs "$PUNTO" ;;
  ext2|ext3|ext4) resize2fs "$ORIGEN" ;;
  *)
    echo "no sé agrandar un sistema de archivos $TIPO"
    exit 1
    ;;
esac
echo "--- lsblk"
lsblk
echo "--- df -h $PUNTO"
df -h "$PUNTO"
