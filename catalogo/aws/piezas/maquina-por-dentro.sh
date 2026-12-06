#!/bin/bash
# Lo que la máquina ve de sí misma.
echo "--- máquina"
hostname -f
echo "--- cpu y memoria"
echo "vcpu: $(nproc)"
free -h
echo "--- discos"
lsblk -o NAME,SIZE,FSTYPE,MOUNTPOINTS
df -h -x tmpfs -x devtmpfs
echo "--- servicios"
for s in {servicios}; do
  echo "$s: $(systemctl is-active "$s" 2>/dev/null || true)"
done
