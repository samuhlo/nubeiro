#!/bin/bash
# Apache con una página que dice quién la montó. Corre al arrancar la máquina.
dnf install -y httpd
systemctl enable --now httpd
echo "<h1>{web_texto}</h1><p>$(hostname -f)</p>" > /var/www/html/index.html

# Segundo disco: se espera a que lo adjunten, se formatea si está vacío y se
# monta con fstab (nofail: si un día no está, la máquina arranca igual).
if [ "{montar_disco}" = "sí" ]; then
  (
    for i in $(seq 60); do
      for d in /dev/nvme1n1 /dev/xvdf /dev/sdf; do
        if [ -b "$d" ]; then
          blkid "$d" >/dev/null || mkfs.{disco_fs} "$d"
          mkdir -p "{disco_punto}"
          echo "UUID=$(blkid -s UUID -o value "$d") {disco_punto} {disco_fs} defaults,nofail 0 2" >> /etc/fstab
          mount -a
          exit 0
        fi
      done
      sleep 5
    done
  ) &
fi
