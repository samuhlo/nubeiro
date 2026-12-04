#!/bin/bash
# Apache con una página que dice quién la montó. Corre al arrancar la máquina.
dnf install -y httpd
systemctl enable --now httpd
echo "<h1>{web_texto}</h1><p>$(hostname -f)</p>" > /var/www/html/index.html
