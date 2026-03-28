import os
import sys
import json
import traceback
import socket
import io
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

# 全局编译缓存
cache = {}

class TraceLogger(io.TextIOBase):
    """带 TraceID 前缀的日志输出器"""
    def __init__(self, trace_id, original_stdout):
        self.trace_id = trace_id
        self.original_stdout = original_stdout

    def write(self, s):
        if not s.strip():
            return self.original_stdout.write(s)
        
        prefix = f"[TraceID: {self.trace_id}] [Python] " if self.trace_id else "[Python] "
        lines = s.splitlines(keepends=True)
        for line in lines:
            self.original_stdout.write(prefix + line)
        return len(s)

class SafeJSONEncoder(json.JSONEncoder):
    """安全的 JSON 序列化器，遇到无法序列化的对象时转换为字符串"""
    def default(self, obj):
        try:
            return super().default(obj)
        except TypeError:
            return str(obj)

class Handler(BaseHTTPRequestHandler):
    def do_POST(self):
        if self.path != '/execute':
            self.send_error(404)
            return

        trace_id = self.headers.get('X-Trace-Id', '')
        content_length = int(self.headers['Content-Length'])
        post_data = self.rfile.read(content_length)
        
        try:
            data = json.loads(post_data.decode('utf-8'))
            script_md5 = data['md5']
            script_path = data.get('path')
            req = data.get('req') or {}
            resp_tpl = data.get('resp') or {}

            if script_md5 not in cache:
                if script_path and os.path.exists(script_path):
                    with open(script_path, 'r', encoding='utf-8') as f:
                        content = f.read()
                    cache[script_md5] = compile(content, script_path, 'exec')
                else:
                    raise Exception(f"Script not found at path: {script_path}")
            
            def execute_script():
                globals_dict = {'trace_id': trace_id}
                old_stdout = sys.stdout
                sys.stdout = TraceLogger(trace_id, old_stdout)
                try:
                    exec(cache[script_md5], globals_dict)
                    if 'DoAction' in globals_dict and callable(globals_dict['DoAction']):
                        return globals_dict['DoAction'](req, resp_tpl)
                    else:
                        raise Exception("Function DoAction(req, resp) not found")
                finally:
                    sys.stdout = old_stdout

            res = execute_script()
            out = {"status": "ok", "result": res}
        except Exception:
            out = {"status": "error", "error": traceback.format_exc()}
        
        self.send_response(200)
        self.send_header('Content-type', 'application/json')
        self.end_headers()
        self.wfile.write(json.dumps(out, cls=SafeJSONEncoder, ensure_ascii=False, separators=(',', ':')).encode('utf-8'))

    def log_message(self, format, *args):
        return

class UnixHTTPServer(ThreadingHTTPServer):
    address_family = socket.AF_UNIX
    def server_bind(self):
        self.socket.bind(self.server_address)

if __name__ == "__main__":
    if len(sys.argv) < 2:
        sys.exit(1)
        
    socket_path = sys.argv[1]
    server = UnixHTTPServer(socket_path, Handler)
    server.serve_forever()
