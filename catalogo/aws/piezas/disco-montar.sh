#!/bin/bash
# Formatea un disco si está vacío, lo monta y lo deja en fstab por su UUID.
set -eu
DISCO=""
for d in "{dispositivo}" /dev/sdf /dev/xvdf /dev/nvme1n1; do
  if [ -b "$d" ]; then
    DISCO="$d"
    break
  fi
done
if [ -z "$DISCO" ]; then
  echo "no encuentro el disco {dispositivo}: mira que esté adjuntado a la máquina"
  lsblk
  exit 1
fi
# BLINDAJE: solo se formatea un disco sin nada dentro.
if ! blkid "$DISCO" >/dev/null 2>&1; then
  mkfs.{fs} "$DISCO"
fi
UUID="$(blkid -s UUID -o value "$DISCO")"
if [ -z "$UUID" ]; then
  echo "$DISCO tiene particiones y no un sistema de archivos: no es un disco de datos suelto"
  lsblk -f
  exit 1
fi
mkdir -p "{punto}"
if ! grep -q "$UUID" /etc/fstab; then
  cp /etc/fstab /etc/fstab.bak
  echo "UUID=$UUID {punto} $(blkid -s TYPE -o value "$DISCO") defaults,nofail 0 2" >> /etc/fstab
fi
mount -a
echo "--- lsblk -f"
lsblk -f
echo "--- fstab"
grep "$UUID" /etc/fstab
echo "--- df -h {punto}"
df -h "{punto}"
