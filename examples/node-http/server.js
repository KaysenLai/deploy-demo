const http = require('node:http');

const PROBE_PREFIX = '[log-probe]';

function runLogProbe(logProbe) {
  console.log(`${PROBE_PREFIX} INFO node-http probe=${logProbe}`);
  console.warn(`${PROBE_PREFIX} WARNING node-http probe=${logProbe}`);
  console.log(
    `${PROBE_PREFIX} MULTILINE node-http line1 probe=${logProbe}\n` +
      `${PROBE_PREFIX} MULTILINE node-http line2 probe=${logProbe}`
  );
  if (logProbe === 'error') {
    try {
      throw new Error(`${PROBE_PREFIX} ERROR node-http probe=${logProbe}`);
    } catch (err) {
      console.error(`${PROBE_PREFIX} EXC node-http probe=${logProbe}`, err);
    }
  }
}

const server = http.createServer((req, res) => {
  const url = new URL(req.url, 'http://localhost');

  if (req.method === 'GET' && url.pathname === '/') {
    if (url.searchParams.has('log_probe')) {
      runLogProbe(url.searchParams.get('log_probe'));
    }
    res.writeHead(200, { 'content-type': 'application/json; charset=utf-8' });
    res.end(JSON.stringify({ example: 'node-http', mode: 'framework' }));
    return;
  }

  res.writeHead(404, { 'content-type': 'application/json; charset=utf-8' });
  res.end(JSON.stringify({ error: 'Not Found' }));
});

const port = Number(process.env.PORT || 3000);
server.listen(port, () => {
  console.log(`node-http listening on port ${port}`);
});
