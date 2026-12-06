#!/usr/bin/env python3
"""Hace de GitHub para probar el instalador sin red.

    servidor-entregas.py <carpeta> <archivo del puerto>

Sirve los adjuntos de <carpeta> y, como releases publicadas, las versiones
que haya en <carpeta>/publicadas (una por línea, se relee en cada petición).

    /repos/samuhlo/nubeiro/releases             la lista
    /repos/samuhlo/nubeiro/releases/tags/v<v>   una release
    /d/<adjunto>                                el adjunto
    /roto/<adjunto>                             el adjunto con un byte de más
"""
import http.server
import json
import os
import re
import sys

carpeta, archivo_puerto = sys.argv[1], sys.argv[2]
RELEASES = "/repos/samuhlo/nubeiro/releases"
NOMBRE = re.compile(r"[A-Za-z0-9._+-]+")


def publicadas():
    try:
        with open(os.path.join(carpeta, "publicadas"), encoding="utf-8") as f:
            return [linea.strip() for linea in f if linea.strip()]
    except FileNotFoundError:
        return []


def release(version, base):
    prefijo = f"nubeiro-{version}-"
    adjuntos = sorted(n for n in os.listdir(carpeta) if n.startswith(prefijo))
    return {
        "tag_name": f"v{version}",
        "draft": False,
        "prerelease": "-" in version,
        "assets": [{"name": n, "browser_download_url": f"{base}/d/{n}"} for n in adjuntos],
    }


class Peticion(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        camino = self.path.split("?")[0]
        base = f"http://127.0.0.1:{self.server.server_port}"
        if camino == RELEASES:
            return self.json([release(v, base) for v in publicadas()])
        if camino.startswith(RELEASES + "/tags/v"):
            version = camino[len(RELEASES + "/tags/v"):]
            if version in publicadas():
                return self.json(release(version, base))
            return self.send_error(404)
        for prefijo, de_mas in (("/d/", b""), ("/roto/", b"\0")):
            if camino.startswith(prefijo):
                nombre = camino[len(prefijo):]
                ruta = os.path.join(carpeta, nombre)
                if not NOMBRE.fullmatch(nombre) or not os.path.isfile(ruta):
                    return self.send_error(404)
                with open(ruta, "rb") as f:
                    datos = f.read()
                if not nombre.endswith(".sha256"):
                    datos += de_mas
                return self.cuerpo(datos, "application/octet-stream")
        self.send_error(404)

    def json(self, valor):
        self.cuerpo(json.dumps(valor).encode(), "application/json")

    def cuerpo(self, datos, tipo):
        self.send_response(200)
        self.send_header("Content-Type", tipo)
        self.send_header("Content-Length", str(len(datos)))
        self.end_headers()
        self.wfile.write(datos)

    def log_message(self, *_):
        pass


servidor = http.server.ThreadingHTTPServer(("127.0.0.1", 0), Peticion)
with open(archivo_puerto + ".nuevo", "w", encoding="utf-8") as f:
    f.write(str(servidor.server_port))
os.replace(archivo_puerto + ".nuevo", archivo_puerto)
servidor.serve_forever()
