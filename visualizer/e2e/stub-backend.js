// Stands in for the Go server during E2E tests. `page.route` cannot be used here,
// because `/v1/graph` is also fetched during server-side rendering.
import { createServer } from 'node:http';

const responses = {
	'/v1/info': { version: '0.0.2', vaultAddress: 'http://vault', kvEngine: 'secret' },
	'/v1/graph': {
		prefix: '/',
		children: [
			{
				prefix: 'secret',
				children: [
					{ prefix: 'foo', children: [] },
					{ prefix: 'bar', children: [] }
				]
			},
			{ prefix: 'sys', children: [{ prefix: 'policy', children: [] }] }
		]
	}
};

createServer((req, res) => {
	const body = responses[new URL(req.url, 'http://localhost').pathname];
	res.writeHead(body ? 200 : 404, { 'Content-Type': 'application/json' });
	res.end(JSON.stringify(body ?? {}));
}).listen(8081);
