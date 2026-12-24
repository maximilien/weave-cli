#!/usr/bin/env python3
# SPDX-License-Identifier: MIT
# Copyright (c) 2026 dr.max
"""Exercise the CLI against an explicitly selected disposable local Weaviate.

Uses only Python's standard library. Model replies and vectors are synthetic;
all collection writes, listings, backups and restores use the real database.
"""

import argparse
import http.server
import json
import os
from pathlib import Path
import shutil
import signal
import subprocess
import tempfile
import threading
import time
import urllib.error
import urllib.parse
import urllib.request
import uuid


class Smoke:
    def __init__(self, binary, url, root):
        self.binary = str(binary.resolve())
        self.url = url.rstrip('/')
        self.root = root
        self.collection = 'WeaveSmoke' + uuid.uuid4().hex
        self.created = []
        self.env = {
            key: value for key, value in os.environ.items()
            if not any(part in key for part in ('OPENAI', 'WEAVIATE', 'OPIK', 'VECTOR_DB'))
        }
        self.env.update(HOME=str(root), OPENAI_API_KEY='smoke-not-a-key',
                        WEAVIATE_URL=self.url, VECTOR_DB_TYPE='weaviate-local')
        (root / 'empty.env').write_text('')
        (root / 'config.yaml').write_text(
            'databases:\n  default: smoke\n  vector_databases:\n'
            '    - name: smoke\n      type: weaviate-local\n'
            f'      enabled: true\n      url: {self.url}\n      timeout: 30\n')

    def request(self, path, data=None, method=None):
        request = urllib.request.Request(
            self.url + path, method=method,
            data=json.dumps(data).encode() if data is not None else None,
            headers={'Content-Type': 'application/json'})
        with urllib.request.urlopen(request, timeout=30) as response:
            raw = response.read()
            return json.loads(raw) if raw else None

    def command(self, args):
        return [self.binary, '--config', str(self.root / 'config.yaml'),
                '--env', str(self.root / 'empty.env'), '--weaviate-local', *args]

    def cli(self, label, args, stdin=None, success=True):
        result = subprocess.run(
            self.command(args), cwd=self.root, env=self.env, input=stdin,
            text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
            timeout=120)
        (self.root / (label + '.log')).write_text(result.stdout)
        if (result.returncode == 0) != success:
            raise RuntimeError(f'{label}: exit {result.returncode}\n{result.stdout[-4000:]}')
        print(f'PASS {label}', flush=True)
        return result.stdout

    def objects(self, collection):
        # This bounded smoke fixture must fit in a single 100-object page.
        result = self.request('/v1/objects?class=' + collection + '&limit=100&include=vector')
        items = result.get('objects', [])
        if len(items) >= 100:
            raise RuntimeError('smoke fixture exceeds bounded object listing')
        return items

    def run(self):
        smoke = self

        class Model(http.server.BaseHTTPRequestHandler):
            def log_message(self, *_args):
                pass

            def do_POST(self):
                self.rfile.read(int(self.headers['Content-Length']))
                if self.path != '/v1/chat/completions':
                    self.send_error(404)
                    return
                schema = {
                    'schema': {'collection_name': smoke.collection,
                               'vector_dimensions': 3, 'similarity_metric': 'cosine',
                               'fields': [{'name': name, 'type': 'text',
                                           'indexed': True, 'filterable': True}
                                          for name in ('text', 'content', 'image',
                                                       'image_data', 'url', 'metadata')]},
                    'confidence': 1,
                    'reasoning': 'Recorded smoke response; caller-supplied vectors.'}
                raw = json.dumps({'id': 'smoke', 'choices': [
                    {'index': 0, 'message': {'role': 'assistant', 'content': json.dumps(schema)},
                     'finish_reason': 'stop'}]}).encode()
                self.send_response(200)
                self.send_header('Content-Type', 'application/json')
                self.end_headers()
                self.wfile.write(raw)

        with http.server.ThreadingHTTPServer(('127.0.0.1', 0), Model) as model:
            threading.Thread(target=model.serve_forever, daemon=True).start()
            self.env['OPENAI_BASE_URL'] = f'http://127.0.0.1:{model.server_port}/v1/'
            try:
                self.workflow()
            finally:
                model.shutdown()

    def workflow(self):
        samples = self.root / 'samples'
        samples.mkdir()
        (samples / 'guide.txt').write_text(
            'Live validation preserves full document content.\n' +
            'Every chunk must survive backup and restore.\n' * 20)
        apply = ['schema', 'suggest', str(samples), '--collection', self.collection,
                 '--apply', '--apply-config', str(self.root / 'config.yaml'),
                 '--apply-database', 'smoke']
        # Track only this run's unique names, including an uncertain create outcome.
        self.created.append(self.collection)
        self.cli('apply', apply, self.collection + '\n')
        self.cli('existing-target-rejected', apply, self.collection + '\n', success=False)
        batch = ['document', 'batch', '--directory', str(samples),
                 '--collection', self.collection, '--chunk-size', '200', '--retry', '0']
        self.cli('batch', batch)
        snapshot = self.cli('status', ['document', 'status', '--directory', str(samples), '--json'])
        # Global config notices may precede the JSON object.
        saved = json.loads(snapshot[snapshot.index('{'):])
        assert saved['completed'] == 1 and saved['failed'] == 0, saved
        self.watch_status(samples)
        before = self.objects(self.collection)
        assert len(before) > 1, 'expected multiple text chunks'
        self.cli('resume', batch)
        assert {o['id'] for o in self.objects(self.collection)} == {o['id'] for o in before}
        self.cli('pdf', ['document', 'create', self.collection,
                        str(self.root / 'sample.pdf'), '--skip-all-images'])
        before = self.objects(self.collection)
        assert any('PDF smoke content' in o['properties'].get('content', '') for o in before)
        self.cancel_and_resume()
        before = self.objects(self.collection)
        # Generic batch image ingestion currently returns an explicit unsupported error.
        images = self.root / 'images'
        images.mkdir()
        repo = Path(__file__).resolve().parents[2]
        shutil.copyfile(repo / 'tests/images/test_red.png', images / 'red.png')
        rejection = self.cli('image-unsupported', ['document', 'batch', '--directory', str(images),
                                                  '--collection', self.collection, '--retry', '0'],
                             success=False)
        assert 'image processing not yet implemented' in rejection, rejection
        assert len(self.objects(self.collection)) == len(before)
        # vectorizer:none deliberately requires caller-supplied vectors.
        for index, obj in enumerate(before):
            self.request('/v1/objects/' + self.collection + '/' + obj['id'],
                         {'class': self.collection, 'id': obj['id'],
                          'properties': obj['properties'], 'vector': [float(index + 1), .25, .5]},
                         'PUT')
        before = self.objects(self.collection)
        for mode in ('gzip', 'plain'):
            backup = self.root / (mode + ('.weavebak.gz' if mode == 'gzip' else '.weavebak'))
            restored = self.collection + mode.title()
            self.cli('backup-' + mode, ['backup', 'create', self.collection, '--output', str(backup)] +
                     (['--no-compress'] if mode == 'plain' else []))
            self.cli('validate-' + mode, ['backup', 'validate', str(backup)])
            self.created.append(restored)
            self.cli('restore-' + mode, ['backup', 'restore', str(backup), '--collection', restored])
            after = self.objects(restored)
            (self.root / (mode + '-before.json')).write_text(json.dumps(normalized(before), indent=2))
            (self.root / (mode + '-after.json')).write_text(json.dumps(normalized(after), indent=2))
            assert normalized(after) == normalized(before), f'{mode}: restored data differs'
            print(f'PASS {mode}: {len(after)} IDs, full properties and vectors match', flush=True)
        damaged = self.root / 'damaged.weavebak'
        damaged.write_bytes((self.root / 'gzip.weavebak.gz').read_bytes()[:40])
        self.cli('corrupt-rejected', ['backup', 'validate', str(damaged)], success=False)
        self.cli('corrupt-restore-rejected', ['backup', 'restore', str(damaged),
                 '--collection', self.collection, '--overwrite'], success=False)
        assert normalized(self.objects(self.collection)) == normalized(before), 'invalid restore changed source'

    def watch_status(self, directory):
        path = self.root / 'watch.log'
        with path.open('w') as output:
            process = subprocess.Popen(self.command([
                'document', 'status', '--directory', str(directory), '--json',
                '--watch', '--interval', '100ms']), cwd=self.root, env=self.env,
                text=True, stdout=output, stderr=subprocess.STDOUT)
            try:
                deadline = time.monotonic() + 10
                while '"liveness"' not in path.read_text():
                    if process.poll() is not None or time.monotonic() > deadline:
                        raise RuntimeError('watch failed to emit a snapshot')
                    time.sleep(.01)
                process.send_signal(signal.SIGINT)
                process.wait(timeout=5)
            finally:
                if process.poll() is None:
                    process.kill()
                    process.wait()
        print('PASS status watch emits saved state and exits on Ctrl-C', flush=True)

    def cancel_and_resume(self):
        directory = self.root / 'cancel'
        directory.mkdir()
        files = []
        for index in range(40):
            path = directory / f'file-{index:02d}.txt'
            path.write_text(('cancel resume line ' + 'x' * 60 + '\n') * 4)
            files.append(path)
        args = ['document', 'batch', '--directory', str(directory),
                '--collection', self.collection, '--chunk-size', '200', '--retry', '0']
        process = subprocess.Popen(self.command(args), cwd=self.root, env=self.env,
                                   text=True, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
        try:
            deadline = time.monotonic() + 30
            while not list(directory.glob('*.processed')):
                if process.poll() is not None or time.monotonic() > deadline:
                    raise RuntimeError('batch ended or timed out before cancellation checkpoint')
                time.sleep(.01)
            process.send_signal(signal.SIGINT)
            output, _ = process.communicate(timeout=30)
            (self.root / 'cancel.log').write_text(output)
            assert process.returncode != 0, 'canceled batch reported success'
        finally:
            if process.poll() is None:
                process.kill()
                process.communicate()
        statuses = {path: json.loads(Path(str(path) + '.processed').read_text())
                    for path in files if Path(str(path) + '.processed').exists()}
        completed = {str(path) for path, saved in statuses.items() if saved['success']}
        assert completed and len(completed) < len(files), 'cancellation did not stop queued work'
        # Reconcile incomplete files explicitly. Successful HTTP writes without a
        # successful sidecar are ambiguous; whole-file replay must not duplicate them.
        retained = set()
        for obj in self.objects(self.collection):
            metadata = obj['properties'].get('metadata', '{}')
            metadata = json.loads(metadata) if isinstance(metadata, str) else metadata
            source = metadata.get('storage_path')
            if source in completed:
                retained.add(obj['id'])
            elif source in {str(path) for path in files}:
                self.request('/v1/objects/' + self.collection + '/' + obj['id'], method='DELETE')
        for path in statuses:
            if str(path) not in completed:
                Path(str(path) + '.processed').unlink()
        self.cli('resume-after-reconciliation', args)
        objects = self.objects(self.collection)
        assert retained <= {obj['id'] for obj in objects}, 'completed files were rewritten'
        for path in files:
            chunks = []
            for obj in objects:
                metadata = obj['properties'].get('metadata', '{}')
                metadata = json.loads(metadata) if isinstance(metadata, str) else metadata
                if metadata.get('storage_path') == str(path):
                    chunks.append(obj)
            assert len(chunks) == 2, f'{path.name}: expected two chunks, got {len(chunks)}'
        self.cli('cancel-status', ['document', 'status', '--directory', str(directory), '--json'])
        print('PASS cancellation, explicit partial-file reconciliation and resume', flush=True)

    def cleanup(self):
        for collection in reversed(self.created):
            try:
                self.request('/v1/schema/' + collection, method='DELETE')
            except urllib.error.HTTPError as error:
                if error.code != 404:
                    raise


def normalized(objects):
    return {obj['id']: {'properties': obj['properties'], 'vector': obj.get('vector')}
            for obj in objects}


def write_pdf(path):
    """Minimal text-only PDF, with correct byte offsets and cross-reference table."""
    stream = b'BT /F1 12 Tf 72 720 Td (PDF smoke content survives restore.) Tj ET'
    objects = [b'<< /Type /Catalog /Pages 2 0 R >>',
               b'<< /Type /Pages /Kids [3 0 R] /Count 1 >>',
               b'<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] '
               b'/Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>',
               b'<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>',
               b'<< /Length ' + str(len(stream)).encode() + b' >>\nstream\n' + stream + b'\nendstream']
    data = b'%PDF-1.4\n'
    offsets = [0]
    for index, obj in enumerate(objects, 1):
        offsets.append(len(data))
        data += f'{index} 0 obj\n'.encode() + obj + b'\nendobj\n'
    xref = len(data)
    data += b'xref\n0 6\n0000000000 65535 f \n'
    data += b''.join(f'{offset:010d} 00000 n \n'.encode() for offset in offsets[1:])
    data += f'trailer\n<< /Size 6 /Root 1 0 R >>\nstartxref\n{xref}\n%%EOF\n'.encode()
    path.write_bytes(data)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--url', required=True, help='Disposable local Weaviate URL')
    parser.add_argument('--binary', type=Path, default=Path('bin/weave'))
    args = parser.parse_args()
    target = urllib.parse.urlsplit(args.url)
    if (target.scheme != 'http' or target.hostname not in ('127.0.0.1', 'localhost', '::1')
            or target.username or target.password or target.query or target.fragment
            or target.path not in ('', '/')):
        parser.error('--url must be an HTTP loopback endpoint without credentials or path')
    root = Path(tempfile.mkdtemp(prefix='weave-live-smoke-'))
    print(f'Artifacts: {root}', flush=True)
    smoke = Smoke(args.binary, args.url, root)
    write_pdf(root / 'sample.pdf')
    try:
        version = smoke.request('/v1/meta')['version']
        print(f'Weaviate: {version}', flush=True)
        smoke.run()
    finally:
        smoke.cleanup()
    print('PASS live Weaviate smoke; disposable collections removed', flush=True)


if __name__ == '__main__':
    main()
