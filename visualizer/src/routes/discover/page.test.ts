import { describe, expect, it, vi } from 'vitest';
import { load } from './+page';

const run = (fetch: () => Promise<Response>) =>
	load({ fetch } as unknown as Parameters<typeof load>[0]);

describe('discover load', () => {
	it('returns the graph', async () => {
		const graph = { prefix: '/', children: [] };
		expect(await run(async () => Response.json(graph))).toEqual({ graph });
	});

	it('returns no graph when the backend is unreachable or failing', async () => {
		vi.spyOn(console, 'error').mockImplementation(() => {});
		const unreachable = async () => {
			throw new TypeError('fetch failed');
		};
		const failing = async () => Response.json({ error: 'boom' }, { status: 500 });

		expect(await run(unreachable)).toEqual({ graph: undefined });
		expect(await run(failing)).toEqual({ graph: undefined });
		vi.restoreAllMocks();
	});
});
