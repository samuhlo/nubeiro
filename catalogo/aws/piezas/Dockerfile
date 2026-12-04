# Una web mínima: enseña APP_TITULO y APP_VERSION (variables de la tarea) y
# cuenta las visitas en /datos, que con EFS sobrevive a parar la tarea.
FROM public.ecr.aws/docker/library/python:3.12-alpine
COPY <<'PY' /app.py
import os, http.server, socket
DATOS = "/datos/visitas.txt"
class Web(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        n = 0
        try:
            os.makedirs("/datos", exist_ok=True)
            n = int(open(DATOS).read()) if os.path.exists(DATOS) else 0
            n += 1
            open(DATOS, "w").write(str(n))
        except OSError:
            n = -1
        cuerpo = "<h1>%s</h1><p>versión %s · %s · visitas %s</p>" % (
            os.environ.get("APP_TITULO", "sin título"), os.environ.get("APP_VERSION", "?"),
            socket.gethostname(), n if n >= 0 else "sin /datos")
        self.send_response(200)
        self.send_header("Content-Type", "text/html; charset=utf-8")
        self.end_headers()
        self.wfile.write(cuerpo.encode())
http.server.HTTPServer(("", 80), Web).serve_forever()
PY
EXPOSE 80
CMD ["python", "/app.py"]
